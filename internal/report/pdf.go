package report

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

type PDFRenderer struct {
	ctx          context.Context
	cancelAlloc  context.CancelFunc
	cancelBrowse context.CancelFunc
}

func NewPDFRenderer(parent context.Context) (*PDFRenderer, error) {
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.NoSandbox,
	)
	if path := os.Getenv("CHROME_PATH"); path != "" {
		opts = append(opts, chromedp.ExecPath(path))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(parent, opts...)
	browserCtx, cancelBrowse := chromedp.NewContext(allocCtx)

	if err := chromedp.Run(browserCtx); err != nil {
		cancelBrowse()
		cancelAlloc()
		return nil, fmt.Errorf("start chromium: %w", err)
	}

	slog.With("component", "pdf").Debug("started chromium", "path", os.Getenv("CHROME_PATH"))
	return &PDFRenderer{ctx: browserCtx, cancelAlloc: cancelAlloc, cancelBrowse: cancelBrowse}, nil
}

func (r *PDFRenderer) Render(htmlContent string) ([]byte, error) {
	log := slog.With("component", "pdf")
	runCtx, cancel := context.WithTimeout(r.ctx, 60*time.Second)
	defer cancel()

	start := time.Now()

	var pdf []byte
	err := chromedp.Run(runCtx,
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			tree, err := page.GetFrameTree().Do(ctx)
			if err != nil {
				return err
			}
			return page.SetDocumentContent(tree.Frame.ID, htmlContent).Do(ctx)
		}),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.ActionFunc(func(ctx context.Context) error {
			buf, _, err := page.PrintToPDF().
				WithPrintBackground(true).
				WithPreferCSSPageSize(true).
				WithPaperWidth(8.27).
				WithPaperHeight(11.69).
				WithMarginTop(0).
				WithMarginBottom(0).
				WithMarginLeft(0).
				WithMarginRight(0).
				Do(ctx)
			if err != nil {
				return err
			}
			pdf = buf
			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("render PDF: %w", err)
	}
	log.Debug("rendered PDF", "bytes", len(pdf), "duration", time.Since(start))
	return pdf, nil
}

func (r *PDFRenderer) Close() {
	r.cancelBrowse()
	r.cancelAlloc()
}

func HTMLToPDF(ctx context.Context, htmlContent string) ([]byte, error) {
	r, err := NewPDFRenderer(ctx)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return r.Render(htmlContent)
}
