package golden

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Weeelp/aalang/internal/codegen"
	"github.com/Weeelp/aalang/internal/isa"
	"github.com/Weeelp/aalang/internal/lexer"
	"github.com/Weeelp/aalang/internal/parser"
	"github.com/Weeelp/aalang/internal/proc"
	"gopkg.in/yaml.v3"
)

var update = flag.Bool("update", false, "update golden files")

type caseFile struct {
	Name            string   `yaml:"name"`
	Source          string   `yaml:"source"`
	Input           string   `yaml:"input"`
	Output          string   `yaml:"output"`
	Listing         string   `yaml:"listing"`
	JournalContains []string `yaml:"journal_contains"`
	Ticks           int      `yaml:"ticks"`
	Instructions    int      `yaml:"instructions"`
	Overruns        int      `yaml:"overruns"`
	CacheEnabled    bool     `yaml:"cache_enabled"`
	CacheHits       int      `yaml:"cache_hits"`
	CacheMisses     int      `yaml:"cache_misses"`
}

type result struct {
	output       string
	listing      string
	journal      string
	ticks        int
	instructions int
	overruns     int
	hits         int
	misses       int
}

func TestGolden(t *testing.T) {
	paths, err := filepath.Glob("cases/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no golden cases found")
	}
	for _, path := range paths {
		t.Run(strings.TrimSuffix(filepath.Base(path), ".yaml"), func(t *testing.T) {
			want, err := readCase(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := run(want.Source, []byte(want.Input), want.CacheEnabled)
			if err != nil {
				t.Fatal(err)
			}
			if *update {
				want.Output = got.output
				want.Listing = got.listing
				want.Ticks = got.ticks
				want.Instructions = got.instructions
				want.Overruns = got.overruns
				want.CacheHits = got.hits
				want.CacheMisses = got.misses
				if err := writeCase(path, want); err != nil {
					t.Fatal(err)
				}
				return
			}
			if got.output != want.Output {
				t.Errorf("output mismatch\nwant %q\ngot  %q", want.Output, got.output)
			}
			if got.listing != want.Listing {
				t.Errorf("machine listing mismatch")
			}
			if got.ticks != want.Ticks || got.instructions != want.Instructions {
				t.Errorf("CPU counters mismatch: want ticks=%d instructions=%d, got ticks=%d instructions=%d", want.Ticks, want.Instructions, got.ticks, got.instructions)
			}
			if got.overruns != want.Overruns {
				t.Errorf("overruns mismatch: want %d, got %d", want.Overruns, got.overruns)
			}
			if got.hits != want.CacheHits || got.misses != want.CacheMisses {
				t.Errorf("cache counters mismatch: want hits=%d misses=%d, got hits=%d misses=%d", want.CacheHits, want.CacheMisses, got.hits, got.misses)
			}
			if want.Name == "cache_benchmark" {
				for _, fragment := range []string{"HIT", "MISS", "CACHE  fill line", "WAIT             mem"} {
					if !strings.Contains(got.journal, fragment) {
						t.Errorf("cache journal does not contain %q", fragment)
					}
				}
			}
			for _, fragment := range want.JournalContains {
				if !strings.Contains(got.journal, fragment) {
					t.Errorf("journal does not contain %q", fragment)
				}
			}
		})
	}
}

func readCase(path string) (caseFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return caseFile{}, err
	}
	var c caseFile
	if err := yaml.Unmarshal(data, &c); err != nil {
		return caseFile{}, fmt.Errorf("read %s: %w", path, err)
	}
	return c, nil
}

func writeCase(path string, c caseFile) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func run(source string, input []byte, cacheEnabled bool) (result, error) {
	tree, err := parser.ParseFile(lexer.Lex([]byte(source)))
	if err != nil {
		return result{}, fmt.Errorf("parse: %w", err)
	}
	code, data, err := codegen.New().Compile(tree)
	if err != nil {
		return result{}, fmt.Errorf("compile: %w", err)
	}
	bin, listing, err := isa.Assemble(code, data)
	if err != nil {
		return result{}, fmt.Errorf("assemble: %w", err)
	}
	loadedCode, loadedData, err := isa.Load(bin)
	if err != nil {
		return result{}, fmt.Errorf("load: %w", err)
	}
	cpu := proc.NewProcessor(loadedCode, proc.BuildSchedule(input, 100, 1000))
	if err := cpu.LoadData(loadedData); err != nil {
		return result{}, fmt.Errorf("load data: %w", err)
	}
	var journal bytes.Buffer
	cpu.Log = &journal
	cpu.Cache.Enabled = cacheEnabled
	for cpu.Cycle() && cpu.Tick < 5_000_000 {
	}
	if cpu.Fault != "" {
		return result{}, fmt.Errorf("processor fault: %s", cpu.Fault)
	}
	return result{
		output:       string(cpu.Dev.Output),
		listing:      listing,
		journal:      journal.String(),
		ticks:        cpu.Tick,
		instructions: cpu.Instructions,
		overruns:     cpu.Dev.Overruns,
		hits:         cpu.Cache.Hits,
		misses:       cpu.Cache.Misses,
	}, nil
}
