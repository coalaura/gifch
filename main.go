package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"

	http "github.com/bogdanfinn/fhttp"
	"github.com/coalaura/plain/minimal"
	"github.com/urfave/cli/v3"
)

var Version = "dev"

var log = minimal.New()

func main() {
	command := &cli.Command{
		Name:      "gifch",
		Usage:     "download gifs from various sources",
		Version:   Version,
		ArgsUsage: "<url>",
		Action:    run,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o", "out"},
				Usage:   "output gif name",
			},
		},
	}

	err := command.Run(context.Background(), os.Args)
	log.MustExit(err)
}

func run(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return errors.New("usage: gifch <url> [flags...]")
	}

	raw := cmd.Args().First()

	uri, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid url %q: %v", raw, err)
	}

	name, err := GetOutputName(uri, cmd.String("output"))
	if err != nil {
		return err
	}

	log.Stepf("Fetching %q...\n", name)

	client, err := NewBrowserClient()
	if err != nil {
		return err
	}

	TransformGifUrl(uri)

	req, err := http.NewRequest("GET", uri.String(), nil)
	if err != nil {
		return err
	}

	req.Header = GetImageBrowserHeaders(req)

	resp, err := client.Get(uri.String())
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	// todo: verify response is gif/webp

	log.Stepln("Downloading...")

	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return err
	}

	return nil
}
