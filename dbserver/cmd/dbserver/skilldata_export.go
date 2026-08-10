package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jeanluca/w2pp-openwyd/internal/skillbin"
	"github.com/jeanluca/w2pp-openwyd/internal/store"
)

// runExportSkillData generates a patched-client SkillData.bin from PostgreSQL.
// The known-good base file supplies the proprietary animation bytes and footer;
// only fields represented by skill_definition are overwritten.
func runExportSkillData(args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("export-skilldata", flag.ContinueOnError)
	basePath := fs.String("base", "", "known-good client SkillData.bin used to preserve animation bytes")
	outPath := fs.String("out", "", "destination SkillData.bin")
	dsn := fs.String("dsn", envOr("W2PP_DB_DSN", ""), "PostgreSQL DSN")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *basePath == "" || *outPath == "" || *dsn == "" {
		return fmt.Errorf("-base, -out and -dsn are required")
	}

	base, err := os.ReadFile(*basePath)
	if err != nil {
		return fmt.Errorf("read base SkillData.bin: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		return fmt.Errorf("connect PostgreSQL: %w", err)
	}
	defer pool.Close()
	definitions, err := store.New(pool).ListSkillDefinitions(ctx)
	if err != nil {
		return err
	}
	out, err := skillbin.Render(base, definitions)
	if err != nil {
		return err
	}
	if err := writeFileAtomically(*outPath, out, 0o644); err != nil {
		return fmt.Errorf("write SkillData.bin: %w", err)
	}
	logger.Info("SkillData.bin exported from PostgreSQL", "skills", len(definitions), "out", *outPath)
	return nil
}

func writeFileAtomically(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".skilldata-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
