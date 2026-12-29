package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/spf13/viper"
	cliflag "k8s.io/component-base/cli/flag"

	"github.com/LiangNing7/goutils/pkg/app"
	"github.com/LiangNing7/goutils/pkg/errorsx"
	"github.com/LiangNing7/goutils/pkg/log"
	"github.com/LiangNing7/goutils/pkg/options"
)

type groupedOptions struct {
	HTTP  *options.HTTPOptions `mapstructure:"http"`
	Log   *log.Options         `mapstructure:"log"`
	steps []string
}

var _ app.NamedFlagSetOptions = (*groupedOptions)(nil)

func (o *groupedOptions) Flags() cliflag.NamedFlagSets {
	var sets cliflag.NamedFlagSets
	o.HTTP.AddFlags(sets.FlagSet("http"))
	o.Log.AddFlags(sets.FlagSet("logging"))
	return sets
}

func (o *groupedOptions) Complete() error {
	o.steps = append(o.steps, "complete")
	return o.HTTP.Complete()
}

func (o *groupedOptions) Validate() error {
	o.steps = append(o.steps, "validate")
	return errors.Join(o.HTTP.Validate()...)
}

// Keep the grouped options used by existing services compatible with both callbacks.
// ExecuteContext lets the test inspect the original error before CLI formatting.
func TestGroupedOptionsLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name, addr string
		want       []string
	}{
		{"invalid", "bad", []string{"complete", "validate"}},
		{"startup", "127.0.0.1:0", []string{"complete", "validate", "health", "context"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)
			t.Cleanup(func() { log.Init(log.NewOptions()) })
			o := &groupedOptions{HTTP: options.NewHTTPOptions(), Log: log.NewOptions()}
			cause := errors.New("start failed")
			cmd := app.NewApp("compat", "compatibility test", app.WithOptions(o),
				app.WithNoConfig(), app.WithSilence(), app.WithDefaultValidArgs(),
				app.WithHealthCheckFunc(func() error {
					o.steps = append(o.steps, "health")
					return nil
				}),
				app.WithRunFunc(func() error { t.Fatal("unexpected fallback"); return nil }),
				app.WithRunFuncWithContext(func(context.Context) error {
					o.steps = append(o.steps, "context")
					return fmt.Errorf("serve: %w", errorsx.New(500, "Start", "startup").WithCause(cause))
				}),
			).Command()
			cmd.SetArgs([]string{"--http.addr", tc.addr, "--log.level=warn"})
			err := cmd.ExecuteContext(context.Background())
			if err == nil || !slices.Equal(o.steps, tc.want) {
				t.Fatalf("steps %v, want %v with an error; got %v", o.steps, tc.want, err)
			}
			if o.HTTP.Addr != tc.addr || o.Log.Level != "warn" {
				t.Fatalf("addr=%q, level=%q", o.HTTP.Addr, o.Log.Level)
			}
			if tc.name == "startup" {
				var wrapped *errorsx.ErrorX
				if !errors.Is(err, cause) || !errorsx.As(err, &wrapped) || wrapped.Reason != "Start" {
					t.Fatalf("lost startup error chain: %v", err)
				}
			}
		})
	}
}
