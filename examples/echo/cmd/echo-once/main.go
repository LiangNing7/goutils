package main

import (
	"errors"
	"fmt"

	"github.com/LiangNing7/goutils/pkg/app"
	"github.com/spf13/pflag"
)

type taskOptions struct {
	Fail bool `mapstructure:"fail"`
}

var _ app.FlagSetOptions = (*taskOptions)(nil)

func (o *taskOptions) AddFlags(fs *pflag.FlagSet) {
	fs.BoolVar(&o.Fail, "fail", false, "simulate a task failure")
}

func (o *taskOptions) Complete() error { return nil }
func (o *taskOptions) Validate() error { return nil }

func task(opts *taskOptions) error {
	if opts.Fail {
		return errors.New("task failed")
	}
	fmt.Println("once")
	return nil
}

func main() {
	opts := &taskOptions{}
	app.NewApp("echo-once", "Run a single task",
		app.WithOptions(opts), app.WithDefaultValidArgs(), app.WithSilence(),
		app.WithRunFunc(func() error {
			if err := task(opts); err != nil {
				return fmt.Errorf("echo-once: %w", err)
			}
			return nil
		}),
	).Run()
}
