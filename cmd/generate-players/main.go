// Command generate-players creates deterministic synthetic player CSV data for
// load testing and simulator demonstrations.
package main

import (
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
)

const defaultSeed uint64 = 12345

var multipliers = [...]int{1, 2, 3, 5, 10, 20, 50, 100}

type options struct {
	Count     int
	Seed      uint64
	ChurnRate float64
}

func (o options) validate() error {
	if o.Count <= 0 {
		return errors.New("count must be greater than zero")
	}
	if o.ChurnRate < 0 || o.ChurnRate > 1 {
		return errors.New("churn-rate must be between 0 and 1")
	}
	return nil
}

func main() {
	count := flag.Int("count", 10_000, "number of synthetic players to generate")
	seed := flag.Uint64("seed", defaultSeed, "deterministic RNG seed")
	churnRate := flag.Float64("churn-rate", 0.05, "fraction of players marked about_to_churn (0..1)")
	output := flag.String("output", "generated_players.csv", "output CSV path")
	flag.Parse()

	opts := options{Count: *count, Seed: *seed, ChurnRate: *churnRate}
	if err := opts.validate(); err != nil {
		fatal(err)
	}

	file, err := os.Create(*output)
	if err != nil {
		fatal(err)
	}
	if err := generate(file, opts); err != nil {
		_ = file.Close()
		fatal(err)
	}
	if err := file.Close(); err != nil {
		fatal(fmt.Errorf("close output: %w", err))
	}
}

func generate(w io.Writer, opts options) error {
	if err := opts.validate(); err != nil {
		return err
	}

	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"user_id", "rolls_sink", "avg_multiplier", "about_to_churn"}); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	rng := rand.New(rand.NewPCG(opts.Seed, opts.Seed^0x9e3779b97f4a7c15))
	for i := 1; i <= opts.Count; i++ {
		rollsSink := 100 + rng.IntN(99_901)
		multiplier := multipliers[rng.IntN(len(multipliers))]
		aboutToChurn := rng.Float64() < opts.ChurnRate

		record := []string{
			fmt.Sprintf("player_%08d", i),
			strconv.Itoa(rollsSink),
			strconv.Itoa(multiplier),
			strconv.FormatBool(aboutToChurn),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write player %d: %w", i, err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush CSV: %w", err)
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "generate-players: %v\n", err)
	os.Exit(1)
}
