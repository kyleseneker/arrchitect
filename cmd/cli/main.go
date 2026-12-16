// Command arrchitect exports resources and previews observed changes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/kyleseneker/arrchitect/internal/export"
)

const helpFlag = "--help"

var (
	version = "dev"
	commit  = ""
)

func main() {
	args := os.Args[1:]
	ctx := context.Background()
	if len(args) > 0 && args[0] == "export" {
		var stop context.CancelFunc
		ctx, stop = signal.NotifyContext(ctx, os.Interrupt)
		defer stop()
	}
	if err := run(ctx, args, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "arrchitect:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		usage(stderr)
		return errors.New("no command given")
	}
	switch args[0] {
	case "export":
		return exportCommand(ctx, args[1:], stdout, stderr)
	case "diff":
		return diffCommand(args[1:], stdin, stdout, stderr)
	case "version":
		_, err := fmt.Fprintln(stdout, strings.TrimSpace(version+" "+commit))
		return err
	case "help", "-h", helpFlag:
		usage(stdout)
		return nil
	}
	usage(stderr)
	return fmt.Errorf("unknown command %q", args[0])
}

func usage(w io.Writer) {
	_, _ = fmt.Fprintf(w, `Usage:
  arrchitect export <app> --url URL [flags]   print a config and Secret describing an app
  arrchitect diff                           render an observe plan from Kubernetes JSON on stdin
  arrchitect version

Apps: %s
Run "arrchitect export -h" for export's flags.
`, strings.Join(export.Apps(), ", "))
}

func exportCommand(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "Usage: arrchitect export <%s> --url URL [flags]\n", strings.Join(export.Apps(), "|"))
		fs.PrintDefaults()
	}
	var o export.Options
	fs.StringVar(&o.URL, "url", "", "URL to read the app from")
	fs.StringVar(&o.ConnectionURL, "connection-url", "", "URL the operator should reach the app at, if not --url")
	fs.StringVar(&o.APIKey, "api-key", "",
		"the app's API key (default $ARRCHITECT_API_KEY)")
	fs.StringVar(&o.Username, "username", "",
		"username to sign in with, for apps without an API key (default $ARRCHITECT_USERNAME)")
	fs.StringVar(&o.Password, "password", "",
		"password to sign in with (default $ARRCHITECT_PASSWORD)")
	fs.StringVar(&o.Token, "token", "",
		"the app's token, for Plex (default $ARRCHITECT_TOKEN)")
	fs.StringVar(&o.Name, "name", "", "name of the config (default: the app)")
	fs.StringVar(&o.Namespace, "namespace", "", "namespace for the config and Secret")
	fs.StringVar(&o.SecretName, "secret", "", "name of the Secret (default: <name>-credentials)")
	exclude := fs.String("exclude", "",
		"comma-separated spec fields to leave out, such as indexers when Prowlarr syncs them")
	fs.BoolVar(&o.InsecureSkipVerify, "insecure-skip-verify", false, "skip TLS certificate verification")
	fs.BoolVar(&o.Enforce, "enforce", false,
		"leave out observe mode, so the operator writes to the app as soon as the config is applied")
	secretFile := fs.String("secret-file", "", "write the Secret to this file instead of with the config")
	// Not as the flags' defaults, which the usage prints.
	o.APIKey = os.Getenv("ARRCHITECT_API_KEY")
	o.Username = os.Getenv("ARRCHITECT_USERNAME")
	o.Password = os.Getenv("ARRCHITECT_PASSWORD")
	o.Token = os.Getenv("ARRCHITECT_TOKEN")

	if len(args) > 0 && (args[0] == "-h" || args[0] == helpFlag) {
		fs.Usage()
		return nil
	}
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fs.Usage()
		return errors.New("export needs an app")
	}
	o.App = args[0]
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if o.URL == "" {
		return errors.New("--url is required")
	}
	if o.APIKey == "" && export.NeedsAPIKey(o.App) {
		return errors.New("--api-key or $ARRCHITECT_API_KEY is required")
	}
	if o.Token == "" && export.NeedsToken(o.App) {
		return fmt.Errorf("%s needs --token or $ARRCHITECT_TOKEN", o.App)
	}
	if (o.Username == "" || o.Password == "") && export.NeedsLogin(o.App) &&
		(o.APIKey == "" || !export.TakesAPIKey(o.App)) {
		key := ""
		if export.TakesAPIKey(o.App) {
			key = "--api-key, or "
		}
		return fmt.Errorf("%s needs %s--username and --password, or $ARRCHITECT_USERNAME and $ARRCHITECT_PASSWORD",
			o.App, key)
	}
	if *exclude != "" {
		o.Exclude = strings.Split(*exclude, ",")
	}

	res, err := export.Run(ctx, o)
	if err != nil {
		return err
	}
	out, err := res.YAML()
	if *secretFile != "" {
		var secret []byte
		if secret, err = res.SecretYAML(); err != nil {
			return err
		}
		if err := writePrivate(*secretFile, secret); err != nil {
			return err
		}
		out, err = res.ConfigYAML()
	}
	if err != nil {
		return err
	}
	if _, err := stdout.Write(out); err != nil {
		return err
	}
	for _, w := range res.Warnings {
		_, _ = fmt.Fprintln(stderr, "warning:", w)
	}
	if res.Secret != nil && len(res.Unfilled) > 0 {
		_, _ = fmt.Fprintf(stderr, "%s doesn't reveal these credentials; add them to Secret %s before applying: %s\n",
			o.App, res.Secret.Name, strings.Join(res.Unfilled, ", "))
	}
	return nil
}

// writePrivate writes a file that no other user can read. os.WriteFile sets the
// mode of a file it creates, and leaves an existing one readable by others. An
// existing file is emptied only once it's private, so a refusal loses nothing.
func writePrivate(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	// A pipe or a device, such as /dev/stdout, keeps its mode.
	if info.Mode().IsRegular() {
		if err := f.Chmod(info.Mode().Perm() & 0o600); err != nil {
			return err
		}
		if err := f.Truncate(0); err != nil {
			return err
		}
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Close()
}
