package mail

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/textproto"
	"time"

	"github.com/wneessen/go-mail"

	"berichtsheft-generator/internal/config"
	"berichtsheft-generator/internal/retry"
)

type Attachment struct {
	Name string
	Data []byte
}

func Send(cfg *config.Config, subject, body string, att *Attachment) error {
	log := slog.With("component", "mail")

	msg := mail.NewMsg()
	if err := msg.From(cfg.SMTPFrom); err != nil {
		return fmt.Errorf("invalid SMTP_FROM: %w", err)
	}
	if err := msg.To(cfg.SMTPTo...); err != nil {
		return fmt.Errorf("invalid SMTP_TO: %w", err)
	}
	if len(cfg.SMTPCc) > 0 {
		if err := msg.Cc(cfg.SMTPCc...); err != nil {
			return fmt.Errorf("invalid SMTP_CC: %w", err)
		}
	}
	if len(cfg.SMTPBcc) > 0 {
		if err := msg.Bcc(cfg.SMTPBcc...); err != nil {
			return fmt.Errorf("invalid SMTP_BCC: %w", err)
		}
	}
	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextPlain, body)

	attName, attSize := "", 0
	if att != nil {
		if err := msg.AttachReader(att.Name, bytes.NewReader(att.Data)); err != nil {
			return fmt.Errorf("attach %s: %w", att.Name, err)
		}
		attName, attSize = att.Name, len(att.Data)
	}

	client, err := newClient(cfg)
	if err != nil {
		return err
	}

	log.Info("sending mail",
		"host", cfg.SMTPHost, "port", cfg.SMTPPort, "tls", cfg.SMTPTLS,
		"from", cfg.SMTPFrom, "to", cfg.SMTPTo, "cc", cfg.SMTPCc, "bcc", cfg.SMTPBcc,
		"subject", subject, "attachment", attName, "attachment_bytes", attSize)

	start := time.Now()
	err = retry.Do(context.Background(), cfg.RetryAttempts, cfg.RetryBackoff, retryable, func() error {
		return client.DialAndSend(msg)
	})
	if err != nil {
		log.Error("send mail failed", "subject", subject, "err", err)
		return fmt.Errorf("send mail: %w", err)
	}
	log.Info("mail sent", "subject", subject, "duration", time.Since(start))
	return nil
}

func Verify(cfg *config.Config) error {
	log := slog.With("component", "mail")
	log.Info("verifying SMTP", "host", cfg.SMTPHost, "port", cfg.SMTPPort, "tls", cfg.SMTPTLS)

	client, err := newClient(cfg)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.DialWithContext(ctx); err != nil {
		return fmt.Errorf("dial SMTP: %w", err)
	}
	if err := client.Close(); err != nil {
		return fmt.Errorf("close SMTP: %w", err)
	}
	return nil
}

func newClient(cfg *config.Config) (*mail.Client, error) {
	opts := []mail.Option{mail.WithPort(cfg.SMTPPort)}
	switch cfg.SMTPTLS {
	case "ssl":
		opts = append(opts, mail.WithSSL())
	case "none":
		opts = append(opts, mail.WithTLSPolicy(mail.NoTLS))
	default:
		opts = append(opts, mail.WithTLSPolicy(mail.TLSMandatory))
	}
	if cfg.SMTPUsername != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.SMTPUsername),
			mail.WithPassword(cfg.SMTPPassword),
		)
	}

	client, err := mail.NewClient(cfg.SMTPHost, opts...)
	if err != nil {
		return nil, fmt.Errorf("smtp client: %w", err)
	}
	return client, nil
}

func retryable(err error) bool {
	if err == nil {
		return false
	}

	var sendErr *mail.SendError
	if errors.As(err, &sendErr) {
		return sendErr.IsTemp()
	}

	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		return protoErr.Code < 500
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	return false
}
