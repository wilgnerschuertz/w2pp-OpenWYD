// Command dbserver is the persistence service (DBSrv). It ships the one-shot
// account-file converter and the gRPC AccountService (api/db/v1) that tmServer
// consumes over gRPC+mTLS (migration-plan.md §3.5).
//
// Usage:
//
//	dbserver convert -accounts <dir> [-dsn <postgres-url>]
//	dbserver serve [-addr :7514] -dsn <postgres-url> [-tls-cert … -tls-key … -tls-ca …]
//	dbserver seed-account -name <login> -pass <password> [-dsn <postgres-url>]
//
// convert: without -dsn it is a dry run; with -dsn it applies migrations and
// persists each converted account. serve: applies migrations then serves gRPC.
// seed-account: creates a single password-only account (no characters) for local
// testing; the player creates characters in the client. Idempotent.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/encoding/charmap"
	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/dbserver/internal/convert"
	"github.com/jeanluca/w2pp-openwyd/dbserver/internal/grpcsrv"
	"github.com/jeanluca/w2pp-openwyd/internal/domain"
	"github.com/jeanluca/w2pp-openwyd/internal/npctemplate"
	"github.com/jeanluca/w2pp-openwyd/internal/savefmt"
	"github.com/jeanluca/w2pp-openwyd/internal/secret"
	"github.com/jeanluca/w2pp-openwyd/internal/secure"
	"github.com/jeanluca/w2pp-openwyd/internal/store"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "convert":
		if err := runConvert(os.Args[2:], logger); err != nil {
			logger.Error("convert failed", "err", err)
			os.Exit(1)
		}
	case "serve":
		if err := runServe(os.Args[2:], logger); err != nil {
			logger.Error("serve failed", "err", err)
			os.Exit(1)
		}
	case "seed-account":
		if err := runSeedAccount(os.Args[2:], logger); err != nil {
			logger.Error("seed-account failed", "err", err)
			os.Exit(1)
		}
	case "import-npcs":
		if err := runImportNPCs(os.Args[2:], logger); err != nil {
			logger.Error("import-npcs failed", "err", err)
			os.Exit(1)
		}
	case "import-mob-stats":
		if err := runImportMobStats(os.Args[2:], logger); err != nil {
			logger.Error("import-mob-stats failed", "err", err)
			os.Exit(1)
		}
	case "import-mob-templates":
		if err := runImportMobTemplates(os.Args[2:], logger); err != nil {
			logger.Error("import-mob-templates failed", "err", err)
			os.Exit(1)
		}
	case "import-mob-drops":
		if err := runImportMobDrops(os.Args[2:], logger); err != nil {
			logger.Error("import-mob-drops failed", "err", err)
			os.Exit(1)
		}
	case "import-prime-savebuff":
		if err := runImportPrimeSaveBuff(os.Args[2:], logger); err != nil {
			logger.Error("import-prime-savebuff failed", "err", err)
			os.Exit(1)
		}
	case "import-mob-generators":
		if err := runImportMobGenerators(os.Args[2:], logger); err != nil {
			logger.Error("import-mob-generators failed", "err", err)
			os.Exit(1)
		}
	case "import-item-catalog":
		if err := runImportItemCatalog(os.Args[2:], logger); err != nil {
			logger.Error("import-item-catalog failed", "err", err)
			os.Exit(1)
		}
	case "import-rates":
		if err := runImportRates(os.Args[2:], logger); err != nil {
			logger.Error("import-rates failed", "err", err)
			os.Exit(1)
		}
	case "export-skilldata":
		if err := runExportSkillData(os.Args[2:], logger); err != nil {
			logger.Error("export-skilldata failed", "err", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  dbserver convert -accounts <dir> [-dsn <postgres-url>]")
	fmt.Fprintln(os.Stderr, "  dbserver serve [-addr :7514] -dsn <postgres-url> [-tls-cert -tls-key -tls-ca]")
	fmt.Fprintln(os.Stderr, "  dbserver seed-account -name <login> -pass <password> [-dsn <postgres-url>]")
	fmt.Fprintln(os.Stderr, "  dbserver import-npcs -content <Release/> [-dsn <postgres-url>]")
	fmt.Fprintln(os.Stderr, "  dbserver import-mob-stats -content <Release/> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-mob-templates -content <Release/> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-mob-drops -content <Release/> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-prime-savebuff -dir <TMSrv/run/SaveBuff> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-mob-generators -file <TMSrv/run/NPCGener.txt> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-item-catalog -file <Common/ItemList.csv> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver import-rates -comp <Common/Settings/CompRate.txt> -sanc <Common/Settings/SancRate.txt> -dsn <postgres-url>")
	fmt.Fprintln(os.Stderr, "  dbserver export-skilldata -base <client/SkillData.bin> -out <SkillData.bin> -dsn <postgres-url>")
}

type primeSaveBuff struct {
	Buff struct {
		BoxExp  int32 `json:"BOXEXP"`
		PVM     int32 `json:"PVM"`
		Health  int32 `json:"SAUDE"`
		Sephira int32 `json:"SEPHIRA"`
	} `json:"BUFF"`
}

type primeSaveBuffEntry struct {
	CharacterName string
	BoxExp        int32
	PVM           int32
	Health        int32
	Sephira       int32
}

// loadPrimeSaveBuff reads the Prime 7.69 auxiliary state without treating the
// JSON files as runtime storage. The filename is the legacy character key.
func loadPrimeSaveBuff(dir string) ([]primeSaveBuffEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read SaveBuff directory: %w", err)
	}
	out := make([]primeSaveBuffEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		blob, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read SaveBuff %q: %w", entry.Name(), err)
		}
		var value primeSaveBuff
		if err := json.Unmarshal(blob, &value); err != nil {
			return nil, fmt.Errorf("decode SaveBuff %q: %w", entry.Name(), err)
		}
		name := strings.TrimSpace(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		if name == "" {
			return nil, fmt.Errorf("empty character name in SaveBuff file %q", entry.Name())
		}
		out = append(out, primeSaveBuffEntry{CharacterName: name, BoxExp: value.Buff.BoxExp, PVM: value.Buff.PVM, Health: value.Buff.Health, Sephira: value.Buff.Sephira})
	}
	return out, nil
}

func runImportPrimeSaveBuff(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-prime-savebuff", flag.ContinueOnError)
	dir := fs.String("dir", "", "path to Prime TMSrv/run/SaveBuff")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" || *dsn == "" {
		return fmt.Errorf("-dir and -dsn are required")
	}
	values, err := loadPrimeSaveBuff(*dir)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	imported, missing := 0, 0
	for _, value := range values {
		var characterID int64
		err := pool.QueryRow(ctx, `SELECT id FROM character WHERE lower(name) = lower($1)`, value.CharacterName).Scan(&characterID)
		if errors.Is(err, pgx.ErrNoRows) {
			missing++
			continue
		}
		if err != nil {
			return fmt.Errorf("find character %q: %w", value.CharacterName, err)
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO character_aux_state (character_id, box_exp, pvm, health, sephira)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (character_id) DO UPDATE SET
				box_exp = EXCLUDED.box_exp, pvm = EXCLUDED.pvm, health = EXCLUDED.health,
				sephira = EXCLUDED.sephira, updated_at = now()`,
			characterID, value.BoxExp, value.PVM, value.Health, value.Sephira)
		if err != nil {
			return fmt.Errorf("save auxiliary state for %q: %w", value.CharacterName, err)
		}
		imported++
	}
	logger.Info("Prime SaveBuff imported", "files", len(values), "imported", imported, "missing_characters", missing)
	return nil
}

// runImportMobGenerators imports the populated Prime NPCGener.txt content into
// PostgreSQL. It mirrors the legacy SQLite generator tables while preserving
// the block index, which is the TM runtime's stable generator identity.
func runImportMobGenerators(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-mob-generators", flag.ContinueOnError)
	file := fs.String("file", "", "path to Prime NPCGener.txt")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" || *dsn == "" {
		return fmt.Errorf("-file and -dsn are required")
	}
	gens, err := parsePrimeNPCGenerators(*file)
	if err != nil {
		return fmt.Errorf("load NPCGener: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin generator import: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for id, gen := range gens {
		_, err = tx.Exec(ctx, `
			INSERT INTO mob_spawn_generator (generator_id, leader_template, follower_template, minute_generate, max_num_mob, min_group, max_group, formation, route_type)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			ON CONFLICT (generator_id) DO UPDATE SET leader_template=EXCLUDED.leader_template, follower_template=EXCLUDED.follower_template,
			minute_generate=EXCLUDED.minute_generate, max_num_mob=EXCLUDED.max_num_mob, min_group=EXCLUDED.min_group,
			max_group=EXCLUDED.max_group, formation=EXCLUDED.formation, route_type=EXCLUDED.route_type, updated_at=now()`,
			id, gen.Leader, gen.Follower, gen.MinuteGenerate, gen.MaxNumMob, gen.MinGroup, gen.MaxGroup, gen.Formation, gen.RouteType)
		if err != nil {
			return fmt.Errorf("upsert generator %d: %w", id, err)
		}
		if _, err = tx.Exec(ctx, `DELETE FROM mob_spawn_waypoint WHERE generator_id=$1`, id); err != nil {
			return fmt.Errorf("clear generator %d waypoints: %w", id, err)
		}
		if _, err = tx.Exec(ctx, `DELETE FROM mob_spawn_action WHERE generator_id=$1`, id); err != nil {
			return fmt.Errorf("clear generator %d actions: %w", id, err)
		}
		for waypoint := range gen.SegX {
			if _, err = tx.Exec(ctx, `INSERT INTO mob_spawn_waypoint (generator_id, waypoint, x, y, range, wait) VALUES ($1,$2,$3,$4,$5,$6)`, id, waypoint, gen.SegX[waypoint], gen.SegY[waypoint], gen.SegRange[waypoint], gen.SegWait[waypoint]); err != nil {
				return fmt.Errorf("insert generator %d waypoint %d: %w", id, waypoint, err)
			}
		}
		for slot, action := range gen.FightAction {
			if action != "" {
				if _, err = tx.Exec(ctx, `INSERT INTO mob_spawn_action (generator_id, phase, action_slot, action) VALUES ($1,'fight',$2,$3)`, id, slot, action); err != nil {
					return fmt.Errorf("insert generator %d fight action %d: %w", id, slot, err)
				}
			}
		}
		for slot, action := range gen.DieAction {
			if action != "" {
				if _, err = tx.Exec(ctx, `INSERT INTO mob_spawn_action (generator_id, phase, action_slot, action) VALUES ($1,'die',$2,$3)`, id, slot, action); err != nil {
					return fmt.Errorf("insert generator %d die action %d: %w", id, slot, err)
				}
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit generator import: %w", err)
	}
	logger.Info("Prime mob generators imported", "generators", len(gens))
	return nil
}

type itemCatalogRow struct {
	Index, Price, Unique, Position, Extra, Grade int
	Name, Mesh, SourceRow                        string
	Req                                          [5]int
	Effects                                      []struct {
		Code  string
		Value int
	}
}

func parseItemCatalog(path string) ([]itemCatalogRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open ItemList: %w", err)
	}
	defer f.Close()
	var out []itemCatalogRow
	sc := bufio.NewScanner(charmap.ISO8859_1.NewDecoder().Reader(f))
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Split(line, ",")
		if len(fields) < 9 {
			continue
		}
		index, err := strconv.Atoi(strings.TrimSpace(fields[0]))
		if err != nil || index < 0 {
			continue
		}
		toInt := func(i int) int { n, _ := strconv.Atoi(strings.TrimSpace(fields[i])); return n }
		row := itemCatalogRow{Index: index, Name: strings.TrimSpace(fields[1]), Mesh: strings.TrimSpace(fields[2]), Unique: toInt(4), Price: toInt(5), Position: toInt(6), Extra: toInt(7), Grade: toInt(8), SourceRow: line}
		for i, raw := range strings.Split(strings.TrimSpace(fields[3]), ".") {
			if i < len(row.Req) {
				row.Req[i], _ = strconv.Atoi(raw)
			}
		}
		for i := 0; i+1 < len(fields); i++ {
			code := strings.TrimSpace(fields[i])
			if !strings.HasPrefix(code, "EF_") {
				continue
			}
			value, convErr := strconv.Atoi(strings.TrimSpace(fields[i+1]))
			if convErr != nil {
				continue
			}
			row.Effects = append(row.Effects, struct {
				Code  string
				Value int
			}{code, value})
		}
		out = append(out, row)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read ItemList: %w", err)
	}
	return out, nil
}

func runImportItemCatalog(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-item-catalog", flag.ContinueOnError)
	file := fs.String("file", "", "path to ItemList.csv")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" || *dsn == "" {
		return fmt.Errorf("-file and -dsn are required")
	}
	rows, err := parseItemCatalog(*file)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin catalog import: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, row := range rows {
		_, err = tx.Exec(ctx, `INSERT INTO item_definition (item_index,name,mesh,req_level,req_str,req_int,req_dex,req_con,price,unique_code,position_code,extra,grade,source_row) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT (item_index) DO UPDATE SET name=EXCLUDED.name,mesh=EXCLUDED.mesh,req_level=EXCLUDED.req_level,req_str=EXCLUDED.req_str,req_int=EXCLUDED.req_int,req_dex=EXCLUDED.req_dex,req_con=EXCLUDED.req_con,price=EXCLUDED.price,unique_code=EXCLUDED.unique_code,position_code=EXCLUDED.position_code,extra=EXCLUDED.extra,grade=EXCLUDED.grade,source_row=EXCLUDED.source_row,updated_at=now()`, row.Index, row.Name, row.Mesh, row.Req[0], row.Req[1], row.Req[2], row.Req[3], row.Req[4], row.Price, row.Unique, row.Position, row.Extra, row.Grade, row.SourceRow)
		if err != nil {
			return fmt.Errorf("upsert item %d: %w", row.Index, err)
		}
		if _, err = tx.Exec(ctx, `DELETE FROM item_definition_effect WHERE item_index=$1`, row.Index); err != nil {
			return err
		}
		for slot, effect := range row.Effects {
			if _, err = tx.Exec(ctx, `INSERT INTO item_definition_effect (item_index,effect_slot,effect_code,effect_value) VALUES ($1,$2,$3,$4)`, row.Index, slot, effect.Code, effect.Value); err != nil {
				return fmt.Errorf("insert item %d effect %d: %w", row.Index, slot, err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit catalog import: %w", err)
	}
	logger.Info("ItemList catalog imported", "items", len(rows))
	return nil
}

// primeNPCGenerator is the database import projection of one NPCGener block.
// It intentionally contains only durable spawn recipe fields; CurrentNumMob is
// owned by the TM world loop and is never persisted as configuration.
type primeNPCGenerator struct {
	Leader, Follower                                    string
	MinuteGenerate                                      int
	MinGroup, MaxGroup, MaxNumMob, RouteType, Formation int
	SegX, SegY                                          [5]int16
	SegRange, SegWait                                   [5]int
	FightAction, DieAction                              [4]string
}

func parsePrimeNPCGenerators(path string) ([]primeNPCGenerator, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open NPCGener: %w", err)
	}
	defer f.Close()
	var out []primeNPCGenerator
	var current *primeNPCGenerator
	flush := func() {
		if current != nil && current.Leader != "" {
			out = append(out, *current)
		}
	}
	value := func(raw string) int { n, _ := strconv.Atoi(strings.TrimSpace(raw)); return n }
	setAction := func(actions *[4]string, raw string) {
		for i := range actions {
			if actions[i] == "" {
				actions[i] = raw
				return
			}
		}
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "#") {
			flush()
			current = &primeNPCGenerator{MinGroup: 1}
			continue
		}
		if current == nil {
			continue
		}
		key, raw, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, raw = strings.TrimSpace(key), strings.TrimSpace(raw)
		switch key {
		case "Leader":
			current.Leader = raw
		case "Follower":
			if raw != "0" {
				current.Follower = raw
			}
		case "MinuteGenerate":
			current.MinuteGenerate = value(raw)
		case "MinGroup":
			current.MinGroup = value(raw)
		case "MaxGroup":
			current.MaxGroup = value(raw)
		case "MaxNumMob":
			current.MaxNumMob = value(raw)
		case "RouteType":
			current.RouteType = value(raw)
		case "Formation":
			current.Formation = value(raw)
		case "FightAction":
			setAction(&current.FightAction, raw)
		case "DieAction":
			setAction(&current.DieAction, raw)
		case "StartX":
			current.SegX[0] = int16(value(raw))
		case "StartY":
			current.SegY[0] = int16(value(raw))
		case "StartRange":
			current.SegRange[0] = value(raw)
		case "StartWait":
			current.SegWait[0] = value(raw)
		case "DestX":
			current.SegX[4] = int16(value(raw))
		case "DestY":
			current.SegY[4] = int16(value(raw))
		case "DestRange":
			current.SegRange[4] = value(raw)
		case "DestWait":
			current.SegWait[4] = value(raw)
		default:
			for _, action := range []struct {
				prefix string
				target *[4]string
			}{{"FightAction", &current.FightAction}, {"DieAction", &current.DieAction}} {
				if strings.HasPrefix(key, action.prefix) {
					suffix := strings.TrimPrefix(key, action.prefix)
					if i, convErr := strconv.Atoi(suffix); convErr == nil && i >= 1 && i <= 4 {
						action.target[i-1] = raw
						goto parsed
					}
				}
			}
			if strings.HasPrefix(key, "Segment") && len(key) > 8 {
				i := int(key[7] - '0')
				if i >= 1 && i <= 3 {
					switch key[8:] {
					case "X":
						current.SegX[i] = int16(value(raw))
					case "Y":
						current.SegY[i] = int16(value(raw))
					case "Range":
						current.SegRange[i] = value(raw)
					case "Wait":
						current.SegWait[i] = value(raw)
					}
				}
			}
		}
	parsed:
	}
	flush()
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("scan NPCGener: %w", err)
	}
	return out, nil
}

func runImportMobDrops(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-mob-drops", flag.ExitOnError)
	contentDir := fs.String("content", "", "path to the Release/ content tree")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *contentDir == "" || *dsn == "" {
		return fmt.Errorf("-content and -dsn are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(*contentDir, "TMsrv", "run", "npc"))
	if err != nil {
		return err
	}
	var rules []domain.MobDropRule
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		blob, readErr := os.ReadFile(filepath.Join(*contentDir, "TMsrv", "run", "npc", entry.Name()))
		if readErr != nil {
			return readErr
		}
		mob, decodeErr := savefmt.DecodeMob(blob)
		if decodeErr != nil {
			continue
		}
		for slot, item := range mob.Carry {
			if item.Index <= 0 {
				continue
			}
			rules = append(rules, domain.MobDropRule{TemplateName: entry.Name(), Slot: int16(slot), ItemIndex: int32(item.Index), Eff1: item.Effects[0].Effect, EffV1: item.Effects[0].Value, Eff2: item.Effects[1].Effect, EffV2: item.Effects[1].Value, Eff3: item.Effects[2].Effect, EffV3: item.Effects[2].Value, RateDivisor: legacyDropRate(slot), Enabled: true})
		}
	}
	inserted, err := store.New(pool).SeedMobDropRules(ctx, rules)
	if err != nil {
		return err
	}
	logger.Info("mob drop catalog imported", "inserted", inserted, "scanned", len(rules))
	return nil
}

func legacyDropRate(slot int) int32 {
	switch {
	case slot <= 7:
		return 900
	case slot <= 11:
		return 4
	case slot <= 15:
		return 900
	case slot <= 23:
		return 20000
	case slot <= 47:
		return 2000
	case slot <= 55:
		return 3000
	case slot == 56:
		return 1
	}
	if slot >= 57 && slot <= 63 {
		return []int32{35, 500, 2500, 5000, 5000, 10000, 20000}[slot-57]
	}
	return 1
}

// runImportMobStats imports the currently shipped STRUCT_MOB values as the
// initial PostgreSQL catalog. It never overwrites existing rows, preserving
// moderator changes; re-run it after adding new template files.
func runImportMobStats(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-mob-stats", flag.ExitOnError)
	contentDir := fs.String("content", "", "path to the Release/ content tree")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *contentDir == "" || *dsn == "" {
		return fmt.Errorf("-content and -dsn are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	st := store.New(pool)
	existing, err := st.ListMobTemplateStats(ctx)
	if err != nil {
		return err
	}
	present := make(map[string]struct{}, len(existing))
	for _, row := range existing {
		present[row.TemplateName] = struct{}{}
	}
	entries, err := os.ReadDir(filepath.Join(*contentDir, "TMsrv", "run", "npc"))
	if err != nil {
		return fmt.Errorf("read templates: %w", err)
	}
	inserted := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, ok := present[name]; ok {
			continue
		}
		blob, readErr := os.ReadFile(filepath.Join(*contentDir, "TMsrv", "run", "npc", name))
		if readErr != nil {
			return readErr
		}
		mob, decodeErr := savefmt.DecodeMob(blob)
		if decodeErr != nil {
			continue
		}
		if err := st.UpsertMobTemplateStat(ctx, mobTemplateStat(name, mob), 0); err != nil {
			return err
		}
		inserted++
	}
	logger.Info("mob stat catalog imported", "inserted", inserted, "existing", len(existing))
	return nil
}

// runImportMobTemplates imports every raw NPC STRUCT_MOB template. PostgreSQL
// retains the exact 816-byte payload so the game server can stop depending on
// Release/TMsrv/run/npc for monster definitions.
func runImportMobTemplates(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-mob-templates", flag.ExitOnError)
	contentDir := fs.String("content", "", "path to the Release/ content tree")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *contentDir == "" || *dsn == "" {
		return fmt.Errorf("-content and -dsn are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(*contentDir, "TMsrv", "run", "npc"))
	if err != nil {
		return fmt.Errorf("read templates: %w", err)
	}
	imported := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		body, readErr := os.ReadFile(filepath.Join(*contentDir, "TMsrv", "run", "npc", entry.Name()))
		if readErr != nil {
			return readErr
		}
		if len(body) != savefmt.MobSize {
			continue
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO mob_binary_template (template_kind, template_key, body)
			VALUES ('npc', $1, $2)
			ON CONFLICT (template_kind, template_key) DO UPDATE
			SET body = EXCLUDED.body, updated_at = now()`, entry.Name(), body); err != nil {
			return fmt.Errorf("upsert template %q: %w", entry.Name(), err)
		}
		imported++
	}
	logger.Info("mob binary templates imported", "templates", imported)
	return nil
}

func mobTemplateStat(name string, mob savefmt.Mob) domain.MobTemplateStat {
	st := domain.MobTemplateStat{TemplateName: name, Clan: mob.Clan, Merchant: mob.Merchant, Class: mob.Class, Coin: mob.Coin, Exp: mob.Exp, SPX: int32(mob.SPX), SPY: int32(mob.SPY), LearnedSkill: mob.LearnedSkill, Magic: mob.Magic, ScoreBonus: mob.ScoreBonus, SpecialBonus: mob.SpecialBonus, SkillBonus: mob.SkillBonus, Critical: mob.Critical, SaveMana: mob.SaveMana, SkillBar: mob.SkillBar, GuildLevel: mob.GuildLevel, RegenHP: mob.RegenHP, RegenMP: mob.RegenMP, Resist: mob.Resist}
	sc := mob.CurrentScore
	st.Level, st.AC, st.Damage = sc.Level, sc.AC, sc.Damage
	st.ChaosRate, st.AttackRun, st.Direction = sc.ChaosRate, sc.AttackRun, sc.Direction
	st.Str, st.Int, st.Dex, st.Con, st.Special = sc.Str, sc.Int, sc.Dex, sc.Con, sc.Special
	st.MaxHp, st.Hp, st.MaxMp, st.Mp = sc.MaxHp, sc.Hp, sc.MaxMp, sc.Mp
	for slot, it := range mob.Equip {
		if it.Empty() {
			continue
		}
		st.Equip = append(st.Equip, domain.MobTemplateEquipItem{Slot: int16(slot), ItemIndex: int32(it.Index), Eff1: it.Effects[0].Effect, EffV1: it.Effects[0].Value, Eff2: it.Effects[1].Effect, EffV2: it.Effects[1].Value, Eff3: it.Effects[2].Effect, EffV3: it.Effects[2].Value})
	}
	return st
}

// runImportNPCs seeds npc_definition (+ npc_shop_item) from the NPCGener.txt
// spawn blocks (npc-editing-plan.md §4.1). It imports only MERCHANT blocks — the
// NPCs whose shop the moderator edits; monsters and non-shop NPCs keep spawning
// from NPCGener.txt. Idempotent by slug, so re-running only adds new blocks.
// Without -dsn it is a dry run that reports what it would import.
func runImportNPCs(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-npcs", flag.ExitOnError)
	contentDir := fs.String("content", "", "path to the Release/ content tree")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN; if unset, dry run")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *contentDir == "" {
		return fmt.Errorf("-content is required")
	}

	defs, err := buildNPCDefinitions(*contentDir, logger)
	if err != nil {
		return err
	}
	logger.Info("scanned NPC generators", "merchant_definitions", len(defs))

	if *dsn == "" {
		logger.Info("dry run (no -dsn) — not persisting")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	inserted, err := store.New(pool).SeedNPCDefinitions(ctx, defs)
	if err != nil {
		return fmt.Errorf("seed npc definitions: %w", err)
	}
	logger.Info("import complete", "inserted", inserted, "already_present", len(defs)-inserted)
	return nil
}

// buildNPCDefinitions parses NPCGener.txt and returns one domain.NPCDefinition
// per MERCHANT spawn block (leader template Merchant != 0), with its shop stock
// read from the template's Carry[]. The slug is stable across re-imports:
// "<legacy-template>-<blockIndex>", while TemplateName is normalized to the
// actual Linux file name. A block whose leader template is missing or is not a
// merchant is skipped.
func buildNPCDefinitions(contentDir string, logger *slog.Logger) ([]domain.NPCDefinition, error) {
	blocks, err := parseNPCGener(filepath.Join(contentDir, "TMsrv", "run", "NPCGener.txt"))
	if err != nil {
		return nil, err
	}
	type loadedTemplate struct {
		mob  *savefmt.Mob
		name string
	}
	templates := make(map[string]loadedTemplate)
	load := func(name string) loadedTemplate {
		if name == "" {
			return loadedTemplate{}
		}
		if m, seen := templates[name]; seen {
			return m
		}
		var out loadedTemplate
		if b, res, terr := npctemplate.Load(contentDir, name); terr == nil {
			if mob, derr := savefmt.DecodeMob(b); derr == nil {
				out.mob = &mob
				out.name = res.Name
			} else {
				logger.Warn("npc template decode failed", "name", name, "err", derr)
			}
		}
		templates[name] = out
		return out
	}

	var out []domain.NPCDefinition
	for i, b := range blocks {
		tmpl := load(b.leader)
		mob := tmpl.mob
		// The shop flag the tmServer honours is CurrentScore.Merchant (STRUCT_MOB
		// offset 104), NOT the top-level Mob.Merchant (offset 17) — read the same
		// field here so importer and runtime agree on what is a merchant.
		if mob == nil || mob.CurrentScore.Merchant == 0 {
			continue // missing template, or a monster / non-shop NPC (stays in NPCGener.txt)
		}
		def := domain.NPCDefinition{
			Slug:         fmt.Sprintf("%s-%d", b.leader, i),
			TemplateName: tmpl.name,
			DisplayName:  cString(mob.Name[:]),
			Enabled:      true,
			PosX:         int32(b.startX),
			PosY:         int32(b.startY),
			RouteType:    int16(b.routeType),
			Merchant:     int16(mob.CurrentScore.Merchant),
		}
		// Slot is the MSG_ShopList display index (0..26); it maps to the real Carry
		// slot via shopCarrySlot (3 tabs of 9). Reading Carry directly would miss
		// tabs 2/3 (Carry[27..35],[54..62]) — the same mapping the tmServer writes
		// (applyShop) and reads back (reqShopList).
		for i := 0; i < 27; i++ {
			c := mob.Carry[shopCarrySlot(i)]
			if c.Index == 0 {
				continue
			}
			effects := c.Effects
			quantity := shopQuantity(&effects)
			def.Shop = append(def.Shop, domain.NPCShopItem{
				Slot:      int16(i),
				ItemIndex: int32(c.Index),
				Quantity:  quantity,
				Eff1:      effects[0].Effect, EffV1: effects[0].Value,
				Eff2: effects[1].Effect, EffV2: effects[1].Value,
				Eff3: effects[2].Effect, EffV3: effects[2].Value,
			})
		}
		out = append(out, def)
	}
	return out, nil
}

// shopCarrySlot maps a MSG_ShopList display index (0..26) to the NPC Carry slot
// it occupies (3 tabs of 9: Carry[0..8],[27..35],[54..62]). Mirrors
// protocol.ShopSlot, which dbserver cannot import (tmserver internal package).
func shopCarrySlot(i int) int { return (i % 9) + (i/9)*27 }

func shopQuantity(effects *[3]savefmt.Effect) int16 {
	quantity := int16(1)
	for i := range effects {
		if effects[i].Effect == 61 {
			if effects[i].Value > 0 {
				quantity = int16(effects[i].Value)
			}
			effects[i] = savefmt.Effect{}
		}
	}
	return quantity
}

// npcGenerBlock is the subset of an NPCGener.txt spawn block the importer needs:
// the leader template name, the Start waypoint (spawn point) and the route type.
type npcGenerBlock struct {
	leader         string
	startX, startY int
	routeType      int
}

// parseNPCGener reads NPCGener.txt. Blocks begin with '#'; lines are "Key:\tvalue";
// '//' lines are comments. This is a minimal text parser for the import (the full
// spawn semantics live in tmserver/internal/content, which the tmServer uses at
// runtime; only the fields the seed needs are read here).
func parseNPCGener(path string) ([]npcGenerBlock, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("import-npcs: open NPCGener: %w", err)
	}
	defer f.Close()

	var out []npcGenerBlock
	var cur *npcGenerBlock
	flush := func() {
		if cur != nil && cur.leader != "" {
			out = append(out, *cur)
		}
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "#") {
			flush()
			cur = &npcGenerBlock{}
			continue
		}
		if cur == nil {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, val = strings.TrimSpace(key), strings.TrimSpace(val)
		switch key {
		case "Leader":
			cur.leader = val
		case "StartX":
			cur.startX = atoiSafe(val)
		case "StartY":
			cur.startY = atoiSafe(val)
		case "RouteType":
			cur.routeType = atoiSafe(val)
		}
	}
	flush()
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("import-npcs: scan NPCGener: %w", err)
	}
	return out, nil
}

// cString trims a fixed-size C string field at its first NUL.
func cString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// runSeedAccount creates one password-only account for local testing. The name
// is canonicalized to lowercase (matching the converter, convert.Account); the
// password is stored only as an argon2id hash (never plaintext). It is
// idempotent: an existing account is left untouched and reported, not an error,
// so the local bring-up script can run repeatedly.
func runSeedAccount(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("seed-account", flag.ExitOnError)
	name := fs.String("name", "", "account login (canonicalized to lowercase)")
	pass := fs.String("pass", "", "account password (hashed with argon2id)")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN (or W2PP_DB_DSN)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *name == "" || *pass == "" {
		return fmt.Errorf("-name and -pass are required")
	}
	if *dsn == "" {
		return fmt.Errorf("-dsn (or W2PP_DB_DSN) is required")
	}
	canonical := strings.ToLower(*name)

	passHash, err := secret.HashSecret(*pass)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	s := store.New(pool)

	if _, err := s.AccountByName(ctx, canonical); err == nil {
		logger.Info("account already exists — leaving untouched", "name", canonical)
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("lookup: %w", err)
	}

	id, err := s.SaveAccount(ctx, domain.Account{Name: canonical, PassHash: passHash})
	if err != nil {
		return fmt.Errorf("save account: %w", err)
	}
	logger.Info("account seeded", "name", canonical, "id", id, "characters", 0)
	return nil
}

// runServe applies migrations and serves the gRPC AccountService until the
// process receives SIGINT/SIGTERM, then stops gracefully.
func runServe(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":7514", "gRPC listen address")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN (or W2PP_DB_DSN)")
	tlsCert := fs.String("tls-cert", os.Getenv("W2PP_TLS_CERT"), "server certificate (PEM)")
	tlsKey := fs.String("tls-key", os.Getenv("W2PP_TLS_KEY"), "server private key (PEM)")
	tlsCA := fs.String("tls-ca", os.Getenv("W2PP_TLS_CA"), "client CA (PEM) for mTLS")
	contentDir := fs.String("content", envOr("W2PP_CONTENT", "/Release"), "path to Release content used only to seed an empty skill catalog")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dsn == "" {
		return fmt.Errorf("-dsn (or W2PP_DB_DSN) is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := newServePool(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	st := store.New(pool)
	go runVIPExpiry(ctx, st, logger)
	if err := ensureSkillCatalog(ctx, st, filepath.Join(*contentDir, "Common", "SkillData.csv")); err != nil {
		return err
	}

	creds, err := secure.ServerCreds(secure.Config{CertFile: *tlsCert, KeyFile: *tlsKey, CAFile: *tlsCA})
	if err != nil {
		return err
	}
	srv := grpc.NewServer(grpc.Creds(creds))
	dbv1.RegisterAccountServiceServer(srv, grpcsrv.New(st))
	dbv1.RegisterNpcConfigServiceServer(srv, grpcsrv.NewNpcConfig(st))
	dbv1.RegisterSkillConfigServiceServer(srv, grpcsrv.NewSkillConfig(st))
	dbv1.RegisterGameContentServiceServer(srv, grpcsrv.NewGameContent(st))
	dbv1.RegisterMobRuleConfigServiceServer(srv, grpcsrv.NewMobRuleConfig(st))
	dbv1.RegisterWorldEventConfigServiceServer(srv, grpcsrv.NewWorldEventConfig(st))

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", *addr, err)
	}
	logger.Info("dbserver serving", "addr", *addr, "mtls", *tlsCert != "", "db_max_conns", pool.Config().MaxConns)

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

// newServePool bounds PostgreSQL concurrency independently from player count.
// The TM coalesces snapshots and dbserver multiplexes them through this pool;
// opening one database connection per player would only create contention.
func newServePool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	cfg.MaxConns = 32
	cfg.MinConns = 4
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	return pool, nil
}

// runVIPExpiry normalizes expired VIP entitlements without relying on a
// database-specific scheduler. The login path also validates the timestamp, so
// an expiry is never usable during the short interval before this daily sweep.
func runVIPExpiry(ctx context.Context, st *store.Store, logger *slog.Logger) {
	expire := func() {
		count, err := st.ExpireVIPs(ctx, time.Now())
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				logger.Error("expire VIP accounts", "err", err)
			}
			return
		}
		if count != 0 {
			logger.Info("expired VIP accounts", "count", count)
		}
	}

	expire()
	for {
		timer := time.NewTimer(nextVIPExpirySweep(time.Now()))
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return
		case <-timer.C:
			expire()
		}
	}
}

func nextVIPExpirySweep(now time.Time) time.Duration {
	target := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	if !target.After(now) {
		target = target.AddDate(0, 0, 1)
	}
	return target.Sub(now)
}

// ensureSkillCatalog imports the legacy file only for a brand-new database.
// Once rows exist, PostgreSQL is the sole source consumed by tmServer and the
// file is never read by gameplay code again.
func ensureSkillCatalog(ctx context.Context, st *store.Store, path string) error {
	existing, err := st.ListSkillDefinitions(ctx)
	if err != nil {
		return fmt.Errorf("list skill catalog: %w", err)
	}
	if len(existing) != 0 {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("skill catalog is empty and seed file %q cannot be opened: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(charmap.ISO8859_1.NewDecoder().Reader(f))
	defs := make([]domain.SkillDefinition, 0, 248)
	for scanner.Scan() {
		fields := strings.Split(strings.TrimSpace(scanner.Text()), ",")
		if len(fields) < 22 {
			continue
		}
		var values [20]int
		valid := true
		for i := range values {
			column := i
			if i >= 13 {
				column += 2 // client-side Act animation columns
			}
			value, convErr := strconv.Atoi(strings.TrimSpace(fields[column]))
			if convErr != nil {
				valid = false
				break
			}
			values[i] = value
		}
		if !valid || values[0] < 0 || values[0] >= 248 {
			continue
		}
		defs = append(defs, domain.SkillDefinition{
			Index: values[0], SkillPoint: values[1], TargetType: values[2], ManaSpent: values[3], Delay: values[4], Range: values[5],
			InstanceType: values[6], InstanceValue: values[7], TickType: values[8], TickValue: values[9], AffectType: values[10], AffectValue: values[11],
			AffectTime: values[12] / 8, InstanceAttribute: values[13], TickAttribute: values[14], Aggressive: values[15], MaxTarget: values[16],
			PartyWide: values[17], AffectResist: values[18], Passive: values[19], Name: strings.TrimSpace(fields[len(fields)-1]),
		})
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read skill seed: %w", err)
	}
	if len(defs) == 0 {
		return fmt.Errorf("skill seed %q yielded no valid rows", path)
	}
	if err := st.UpsertSkillDefinitions(ctx, defs); err != nil {
		return fmt.Errorf("seed skill catalog: %w", err)
	}
	return nil
}

func runImportRates(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("import-rates", flag.ContinueOnError)
	compPath := fs.String("comp", "", "path to CompRate.txt")
	sancPath := fs.String("sanc", "", "path to SancRate.txt")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *compPath == "" || *sancPath == "" || *dsn == "" {
		return fmt.Errorf("-comp, -sanc and -dsn are required")
	}
	parse := func(path string) ([][]string, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var rows [][]string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if fields := strings.Fields(sc.Text()); len(fields) == 3 {
				rows = append(rows, fields)
			}
		}
		return rows, sc.Err()
	}
	comp, err := parse(*compPath)
	if err != nil {
		return fmt.Errorf("read CompRate: %w", err)
	}
	sanc, err := parse(*sancPath)
	if err != nil {
		return fmt.Errorf("read SancRate: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, row := range comp {
		rate, e := strconv.Atoi(row[2])
		if e != nil || rate < 0 || rate > 100 {
			continue
		}
		if _, e = tx.Exec(ctx, `INSERT INTO game_combine_rate (family,rate_key,success_rate) VALUES ($1,$2,$3) ON CONFLICT (family,rate_key) DO UPDATE SET success_rate=EXCLUDED.success_rate,updated_at=now()`, row[0], row[1], rate); e != nil {
			return e
		}
	}
	for _, row := range sanc {
		idx, e1 := strconv.Atoi(row[1])
		rate, e2 := strconv.Atoi(row[2])
		if e1 != nil || e2 != nil || idx < 0 || idx > 11 || rate < 0 || rate > 100 {
			continue
		}
		anvil := strings.ToUpper(row[0])
		if anvil == "ÂMAGO" || anvil == "Ã‚MAGO" {
			anvil = "AMAGO"
		}
		if _, e1 = tx.Exec(ctx, `INSERT INTO game_refine_rate (anvil,level_index,success_rate) VALUES ($1,$2,$3) ON CONFLICT (anvil,level_index) DO UPDATE SET success_rate=EXCLUDED.success_rate,updated_at=now()`, anvil, idx, rate); e1 != nil {
			return e1
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	logger.Info("combine/refine rates imported", "combine", len(comp), "refine", len(sanc))
	return nil
}

// envOr returns the environment value for key, or def when unset.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func runConvert(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	accounts := fs.String("accounts", "", "path to the legacy account/ directory")
	dsn := fs.String("dsn", "", "PostgreSQL DSN; if set, persist (else dry run)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *accounts == "" {
		return fmt.Errorf("-accounts is required")
	}

	rep, err := convert.WalkAccounts(*accounts)
	if err != nil {
		return err
	}
	logger.Info("conversion scan complete",
		"total", rep.Total, "converted", rep.Converted, "skipped", rep.Skipped, "failed", rep.Failed)
	for _, r := range rep.Results {
		switch {
		case r.Err != nil:
			logger.Warn("failed", "path", r.Path, "err", r.Err)
		case r.Skipped != "":
			logger.Warn("skipped", "path", r.Path, "reason", r.Skipped)
		}
	}

	if *dsn == "" {
		logger.Info("dry run (no -dsn) — not persisting")
		if rep.Failed > 0 {
			return fmt.Errorf("%d file(s) failed to convert", rep.Failed)
		}
		return nil
	}
	return persist(rep, *dsn, logger)
}

func persist(rep *convert.Report, dsn string, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()

	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}
	s := store.New(pool)

	imported := 0
	for _, r := range rep.Results {
		if r.Account == nil {
			continue
		}
		if _, err := s.SaveAccount(ctx, *r.Account); err != nil {
			return fmt.Errorf("persist %q: %w", r.Account.Name, err)
		}
		imported++
	}
	logger.Info("import complete", "imported", imported)
	return nil
}
