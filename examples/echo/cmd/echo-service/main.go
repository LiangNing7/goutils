package main

import (
	"context"
	"fmt"
	"net"

	"github.com/LiangNing7/goutils/pkg/app"
	"github.com/LiangNing7/goutils/pkg/options"
	"github.com/spf13/pflag"

	"example.org/echo/internal/echo"
)

type serviceOptions struct {
	Listen string `mapstructure:"listen"`
}

var _ app.FlagSetOptions = (*serviceOptions)(nil)

func (o *serviceOptions) AddFlags(fs *pflag.FlagSet) {
	fs.StringVar(&o.Listen, "listen", o.Listen, "IPv4 loopback address and port")
}

func (o *serviceOptions) Complete() error { return nil }

func (o *serviceOptions) Validate() error {
	if err := options.ValidateAddress(o.Listen); err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	if host, _, _ := net.SplitHostPort(o.Listen); host != "127.0.0.1" {
		return fmt.Errorf("listen: expected 127.0.0.1, got %q", host)
	}
	return nil
}

func run(opts *serviceOptions) app.RunFuncWithContext {
	return func(ctx context.Context) error {
		cfg := echo.Config{Listen: opts.Listen}
		srv, err := cfg.NewServer(ctx)
		if err != nil {
			return fmt.Errorf("start echo: %w", err)
		}
		return srv.Run(ctx)
	}
}

func main() {
	opts := &serviceOptions{Listen: "127.0.0.1:0"}
	app.NewApp("echo-service", "Serve a loopback health check",
		app.WithOptions(opts), app.WithDefaultValidArgs(), app.WithSilence(),
		app.WithRunFuncWithContext(run(opts)),
	).Run()
}
