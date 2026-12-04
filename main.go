package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/coalaura/plain/minimal"
	"github.com/urfave/cli/v3"
)

var Version = "dev"

var log = minimal.New()

func main() {
	command := &cli.Command{
		Name:      "gifch",
		Usage:     "download GIFs and WebP images from direct links, Tenor, Giphy, Imgur, Klipy and image pages",
		Version:   Version,
		ArgsUsage: "<url>",
		Action:    run,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o", "out"},
				Usage:   "output name or directory (extension follows the downloaded format)",
			},
			&cli.DurationFlag{
				Name:  "timeout",
				Usage: "total time allowed for resolving and downloading",
				Value: 2 * time.Minute,
			},
			&cli.IntFlag{
				Name:  "retries",
				Usage: "retry count for temporary request failures",
				Value: 2,
			},
			&cli.Int64Flag{
				Name:  "max-size",
				Usage: "maximum download size in bytes",
				Value: 100 << 20,
			},
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	err := command.Run(ctx, os.Args)
	stop()

	log.MustExit(err)
}

func run(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return errors.New("usage: gifch <url> [flags...]")
	}

	raw := cmd.Args().First()

	uri, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid url %q: %v", raw, err)
	}

	err = validateURL(uri)
	if err != nil {
		return err
	}

	timeout := cmd.Duration("timeout")
	retries := cmd.Int("retries")
	maxSize := cmd.Int64("max-size")

	if timeout <= 0 {
		return errors.New("timeout must be positive")
	}

	if retries < 0 || retries > 10 {
		return errors.New("retries must be between 0 and 10")
	}

	if maxSize <= 0 || maxSize == math.MaxInt64 {
		return errors.New("max-size must be positive and less than 9223372036854775807")
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client, err := NewBrowserClient()
	if err != nil {
		return err
	}

	defer client.Close()

	log.Stepln("Resolving and downloading...")

	fetcher := downloader{
		client:  client,
		retries: retries,
		maxSize: maxSize,
	}

	name, err := fetcher.download(ctx, uri, cmd.String("output"))
	if err != nil {
		return err
	}

	log.Stepf("Saved %q\n", name)

	return nil
}
