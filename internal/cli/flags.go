package flags

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"parallelpull/internal/downloader"
	"parallelpull/internal/urlutil"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var (
	RootCmd = &cobra.Command{
		Use:   "parallelpull",
		Short: "ParallelPull - concurrent batch file downloader",
		Long: `ParallelPull downloads multiple files concurrently from given URLs.
Supports reading URLs from arguments or a file, configurable concurrency,
progress bars, graceful cancellation, and error handling.`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("DEBUG: Entered Run function")

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			signChan := make(chan os.Signal, 1)
			signal.Notify(signChan, os.Interrupt, syscall.SIGTERM)

			go func() {
				<-signChan
				fmt.Println("\nReceived interrupt, cancelling downloads...")
				cancel()
			}()

			listPath := getStringFlag(cmd, "list")
			directURLs := args

			if listPath == "" && len(directURLs) == 0 {
				fmt.Fprintln(os.Stderr, "Error: no URLs provided")
				fmt.Fprintln(os.Stderr, "Provide URLs directly or use --list <file>")
				cmd.Help()
				os.Exit(1)
			}

			fmt.Println("ParallelPull starting... (real download logic coming soon)")
			fmt.Printf("Arguments received: %v\n", args)
			concurrency := getIntFlag(cmd, "concurrency")
			outputDir := getStringFlag(cmd, "output")

			userAgent := getStringFlag(cmd, "user-agent")
			noReferer := getBoolFlag(cmd, "no-referrer")
			stripTracking := getBoolFlag(cmd, "strip-tracking")

			if stripTracking {
				fmt.Fprintln(os.Stderr, "Warning: --strip-tracking enabled — some downloads may behave differently or fail")
			}

			urls, err := urlutil.CollectURLs(args, listPath, stripTracking)

			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				cmd.Help()
				os.Exit(1)
			}

			if err := downloader.PrepareOutputDir(outputDir); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}

			fmt.Println("───────────────────────────────")
			fmt.Printf("ParallelPull\n")
			fmt.Println("───────────────────────────────")
			fmt.Printf("Concurrency:          %d\n", concurrency)
			fmt.Printf("Output directory:     %s\n", outputDir)
			fmt.Printf("URLs to download:     %d (after deduplication)\n", len(urls))
			fmt.Printf("Strip tracking params: %v\n", stripTracking)
			fmt.Printf("User-Agent:           %s\n", userAgent)
			fmt.Printf("No Referer:           %v\n", noReferer)
			fmt.Println("")
			fmt.Println("Starting downloads...")

			if len(urls) == 0 {
				return
			}

			// concurrency control

			var success atomic.Int32
			var failed atomic.Int32

			startTime := time.Now()
			semaphore := make(chan struct{}, concurrency)
			var wg sync.WaitGroup

			for _, url := range urls {
				if ctx.Err() != nil {
					fmt.Fprintf(os.Stderr, "Cancellation in progress - stopping new downloads\n")
					break
				}
				wg.Add(1)
				semaphore <- struct{}{}

				go func(currentUrl string) {
					defer wg.Done()
					defer func() {
						<-semaphore
					}()

					err := downloader.DownloadOne(ctx, currentUrl, outputDir, userAgent, noReferer)

					if err != nil {
						if !errors.Is(err, context.Canceled) {
							fmt.Fprintf(os.Stderr, "Error: %v\n", err)
						}
						failed.Add(1)
					} else {
						success.Add(1)
					}
				}(url)

			}

			wg.Wait()
			duration := time.Since(startTime).Round(time.Second)

			fmt.Println("────────────────────────────────────────")
			fmt.Printf("Completed in %s\n", duration)
			fmt.Printf("Total attempted: %d\n", len(urls))
			fmt.Printf("Successful:      %d\n", success.Load())
			fmt.Printf("Failed / Cancelled: %d\n", failed.Load())
		},
	}
)

func init() {
	RootCmd.Flags().IntP("concurrency", "c", 4, "maximum number of concurrent downloads")
	RootCmd.Flags().String("list", "", "file containing one URL per line")
	RootCmd.Flags().StringP("output", "o", ".", "output directory for downloaded files")

	RootCmd.Flags().String(
		"user-agent",
		"ParallelPull/0.1.0[](https://github.com/YOUR_USERNAME/parallelpull)",
		"custom User-Agent header sent with each request",
	)

	RootCmd.Flags().Bool(
		"no-referrer",
		false,
		"do not send the Referer header (improves privacy)",
	)

	RootCmd.Flags().Bool(
		"strip-tracking",
		false,
		"remove common tracking parameters (utm_*, fbclid, gclid, etc.) from URLs",
	)

	RootCmd.Flags().MarkHidden("strip-tracking") // only show when --help-all or verbose mode
	RootCmd.Version = "0.1.0"
	RootCmd.SetVersionTemplate("{{.Name}} {{.Version}}\n")

}

func getIntFlag(cmd *cobra.Command, flagName string) int {
	v, err := cmd.Flags().GetInt(flagName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Bug: cannot read --%s flag: %v\n", flagName, err)
		os.Exit(1)
	}
	return v
}
func getStringFlag(cmd *cobra.Command, flagName string) string {
	v, err := cmd.Flags().GetString(flagName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Bug: cannot read --%s flag: %v\n", flagName, err)
		os.Exit(1)
	}
	return v
}
func getBoolFlag(cmd *cobra.Command, flagName string) bool {
	v, err := cmd.Flags().GetBool(flagName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Bug: cannot read --%s flag: %v\n", flagName, err)
		os.Exit(1)
	}
	return v
}
