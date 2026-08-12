// Command webserver is the web-api: the gRPC edge the Next.js BFF calls
// server-side (web-platform-plan.md). It owns the web platform's account flows
// (sign-up, credential check) over the same `account` table and argon2id hashing
// as dbServer, but is a SEPARATE service from dbServer's legacy AccountService.
//
// Usage:
//
//	webserver [-addr :7600] -dsn <postgres-url> [-tls-cert … -tls-key … -tls-ca …] [-content <Release/>]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	webv1 "github.com/jeanluca/w2pp-openwyd/api/web/v1"
	"github.com/jeanluca/w2pp-openwyd/internal/secure"
	"github.com/jeanluca/w2pp-openwyd/internal/store"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/account"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/accountmoderation"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/attributemap"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/characters"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/dailyreward"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/donateshop"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/donatetopup"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/droptool"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/grpcsrv"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/itemcatalog"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/mobtemplateadmin"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/mobtemplates"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/npcadmin"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/npctemplates"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/ranking"
	"github.com/jeanluca/w2pp-openwyd/webserver/internal/worldevent"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("webserver failed", "err", err)
		os.Exit(1)
	}
}

// run applies migrations and serves the gRPC AccountWebService until the process
// receives SIGINT/SIGTERM, then stops gracefully. It shares store.Migrate with
// dbServer, so booting either service brings the schema up to date.
func run(logger *slog.Logger) error {
	addr := flag.String("addr", ":7600", "gRPC listen address")
	httpAddr := flag.String("http-addr", ":7601", "public guild-mark HTTP listen address (empty disables)")
	dsn := flag.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN (or W2PP_DB_DSN)")
	tlsCert := flag.String("tls-cert", os.Getenv("W2PP_TLS_CERT"), "server certificate (PEM)")
	tlsKey := flag.String("tls-key", os.Getenv("W2PP_TLS_KEY"), "server private key (PEM)")
	tlsCA := flag.String("tls-ca", os.Getenv("W2PP_TLS_CA"), "client CA (PEM) for mTLS")
	contentDir := flag.String("content", os.Getenv("W2PP_CONTENT"), "path to the Release/ content tree (empty = skip; ListMerchantTemplates/ListItemCatalog return empty lists and the UI falls back to manual entry)")
	flag.Parse()

	if *dsn == "" {
		return fmt.Errorf("-dsn (or W2PP_DB_DSN) is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}

	creds, err := secure.ServerCreds(secure.Config{CertFile: *tlsCert, KeyFile: *tlsKey, CAFile: *tlsCA})
	if err != nil {
		return err
	}
	srv := grpc.NewServer(grpc.Creds(creds))
	st := store.New(pool)
	if *httpAddr != "" {
		go serveGuildMarksHTTP(ctx, *httpAddr, st, logger)
	}
	npcAdmin := npcadmin.New(st)
	mobTemplateAdmin := mobtemplateadmin.New(st)
	donate := donateshop.New(st)
	dailyRwd := dailyreward.New(st)
	topup := donatetopup.New(st)
	attrMap := attributemap.New(st, *contentDir)
	worldEvents := worldevent.New(st)
	accountModeration := accountmoderation.New(st)
	if *contentDir != "" {
		templates, err := npctemplates.Scan(*contentDir, logger)
		if err != nil {
			logger.Warn("npc template scan failed; merchant picker will be empty", "content", *contentDir, "err", err)
		} else {
			logger.Info("scanned merchant npc templates", "count", len(templates))
			npcAdmin.SetTemplates(templates)
		}

		items, err := itemcatalog.Scan(*contentDir)
		if err != nil {
			logger.Warn("item catalog scan failed; item picker will be empty", "content", *contentDir, "err", err)
		} else {
			logger.Info("scanned item catalog", "count", len(items))
			npcAdmin.SetItems(items)
		}

		mobTemplates, err := mobtemplates.Scan(*contentDir, logger)
		if err != nil {
			logger.Warn("mob template scan failed; template picker will be empty", "content", *contentDir, "err", err)
		} else {
			logger.Info("scanned mob templates", "count", len(mobTemplates))
			mobTemplateAdmin.SetTemplates(mobTemplates)
		}
		mobTemplateAdmin.SetTemplateReader(func(name string) ([]byte, error) {
			return os.ReadFile(filepath.Join(*contentDir, "TMsrv", "run", "npc", name))
		})

		exclusions, err := droptool.LoadContentExclusions(*contentDir)
		if err != nil {
			logger.Warn("drop exclusion scan failed; continuing without exclusions", "content", *contentDir, "err", err)
		}
		drops, err := droptool.Scan(*contentDir, logger, droptool.Options{Exclusions: exclusions})
		if err != nil {
			logger.Warn("drop catalog scan failed; DropTool endpoints will be empty", "content", *contentDir, "err", err)
		} else {
			logger.Info("scanned drop catalog", "items", len(drops.Items), "mobs", len(drops.Mobs), "drops", len(drops.Drops))
			npcAdmin.SetDropCatalog(drops)
		}
	}
	webv1.RegisterAccountWebServiceServer(srv, grpcsrv.New(account.New(st)))
	webv1.RegisterAccountModerationServiceServer(srv, grpcsrv.NewAccountModeration(accountModeration))
	webv1.RegisterRankingWebServiceServer(srv, grpcsrv.NewRanking(ranking.New(st)))
	webv1.RegisterCharacterWebServiceServer(srv, grpcsrv.NewCharacters(characters.New(st)))
	webv1.RegisterNpcAdminServiceServer(srv, grpcsrv.NewNpcAdmin(npcAdmin))
	webv1.RegisterMobTemplateAdminServiceServer(srv, grpcsrv.NewMobTemplateAdmin(mobTemplateAdmin))
	webv1.RegisterAttributeMapAdminServiceServer(srv, grpcsrv.NewAttributeMapAdmin(attrMap))
	webv1.RegisterDonateAdminServiceServer(srv, grpcsrv.NewDonateAdmin(donate))
	webv1.RegisterDonateShopServiceServer(srv, grpcsrv.NewDonateShop(donate))
	webv1.RegisterDailyRewardAdminServiceServer(srv, grpcsrv.NewDailyRewardAdmin(dailyRwd))
	webv1.RegisterDailyRewardServiceServer(srv, grpcsrv.NewDailyReward(dailyRwd))
	webv1.RegisterDonateTopupServiceServer(srv, grpcsrv.NewDonateTopup(topup))
	webv1.RegisterWorldEventAdminServiceServer(srv, grpcsrv.NewWorldEventAdmin(worldEvents))

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", *addr, err)
	}
	logger.Info("webserver serving", "addr", *addr, "mtls", *tlsCert != "")

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case <-ctx.Done():
		logger.Info("shutting down")
		srv.GracefulStop()
		return nil
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}

// guildMarkStore is the narrow public-read dependency of the legacy client's
// guild-mark downloader. Marks are never accepted on this unauthenticated path.
type guildMarkStore interface {
	GuildMark(context.Context, uint16) ([]byte, error)
}

func serveGuildMarksHTTP(ctx context.Context, addr string, marks guildMarkStore, logger *slog.Logger) {
	mux := http.NewServeMux()
	mux.HandleFunc("/guildmarks/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/guildmarks/")
		if !strings.HasSuffix(name, ".bmp") || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		id, ok := guildMarkID(name)
		if !ok {
			http.NotFound(w, r)
			return
		}
		mark, err := marks.GuildMark(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			// The maintained client refuses any size other than 630/632 bytes.
			// A white 16x12 BMP makes every newly created guild testable before an
			// administrator uploads its own Base64 mark.
			mark = whiteGuildMarkBMP()
			err = nil
		}
		if err != nil {
			logger.Error("load guild mark", "guild", id, "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/bmp")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(mark)
	})
	srv := &http.Server{Addr: addr, Handler: mux}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	logger.Info("guild mark server listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Warn("guild mark server stopped", "err", err)
	}
}

// guildMarkID accepts both the direct web API form ("42.bmp") and the exact
// filename produced by the legacy client ("c0100000042.bmp"). The first two
// digits are its server group and the next two its channel; guild identity is
// the final four digits.
func guildMarkID(name string) (uint16, bool) {
	stem := strings.TrimSuffix(name, ".bmp")
	if len(stem) == 9 && stem[0] == 'c' {
		stem = stem[5:]
	}
	id, err := strconv.ParseUint(stem, 10, 16)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint16(id), true
}

func whiteGuildMarkBMP() []byte {
	const width, height, offset, size = 16, 12, 54, 630
	mark := make([]byte, size)
	mark[0], mark[1] = 'B', 'M'
	mark[2] = byte(size & 0xFF)
	mark[3] = byte(size >> 8)
	mark[10] = offset
	mark[14] = 40 // BITMAPINFOHEADER size
	mark[18], mark[22] = width, height
	mark[26] = 1  // planes
	mark[28] = 24 // BGR, 24 bits/pixel
	for i := offset; i < len(mark); i++ {
		mark[i] = 0xFF
	}
	return mark
}

// envOr returns the environment value for key, or def when unset.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
