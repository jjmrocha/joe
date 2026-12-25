package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jjmrocha/joe/internal/app"
	"github.com/jjmrocha/joe/internal/cli"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/jjmrocha/joe/internal/setup"
)

func main() {
	dirs, err := config.ResolveDirs()
	if err != nil {
		log.Fatal(err)
	}

	args, err := cli.Parse(os.Args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%v\n\n", err)
		cli.Usage(os.Stderr, dirs.Debug)
		os.Exit(1)
	}

	if args.Help {
		cli.Usage(os.Stdout, dirs.Debug)
		os.Exit(0)
	}

	if err = setup.EnsureProfile(dirs, os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	go func() {
		<-ctx.Done()
		stop()
	}()

	if err = setup.SyncSkills(ctx, dirs, os.Stdout); err != nil {
		log.Fatal(err)
	}

	cfg, err := config.Load(dirs, args.Profile)
	if err != nil {
		log.Fatal(err)
	}

	appCfg := app.Config{
		Profile:     cfg,
		ProfileName: args.Profile,
		Dirs:        dirs,
		SessionID:   args.SessionID,
		Debug:       args.Debug,
	}

	if err := app.Run(ctx, appCfg); err != nil {
		if ctx.Err() != nil {
			os.Exit(1)
		}

		log.Fatal(err)
	}
}
