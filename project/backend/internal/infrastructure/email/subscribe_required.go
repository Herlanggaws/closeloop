package email

import (
	"fmt"
	"html"
	"strings"
	"time"
)

// EarlyAccessPromoCode is the Indie early-access discount (backend-only; never put in public frontend).
const EarlyAccessPromoCode = "EARLY50"

type SubscribeRequiredMail struct {
	To           string
	GreetingName string
	OrgName      string
	Plan         string
	Deadline     time.Time
	PricingURL   string
	PromoCode    string // Indie only; empty for Studio (no EARLY50)
}

func SubscribeRequiredSubject() string {
	return "Action needed: subscribe to keep your Saidloop plan"
}

func RenderSubscribeRequiredHTML(m SubscribeRequiredMail) string {
	greeting := html.EscapeString(fallback(m.GreetingName, "there"))
	subject := html.EscapeString(SubscribeRequiredSubject())
	org := html.EscapeString(fallback(m.OrgName, "your workspace"))
	plan := html.EscapeString(strings.ToLower(strings.TrimSpace(m.Plan)))
	if plan == "" {
		plan = "paid"
	}
	deadline := html.EscapeString(m.Deadline.UTC().Format("January 2, 2006"))
	pricingURL := html.EscapeString(m.PricingURL)

	ctaLabel := "Subscribe"
	promoBlock := ""
	if code := strings.TrimSpace(m.PromoCode); code != "" {
		escaped := html.EscapeString(code)
		ctaLabel = "Subscribe with your code"
		promoBlock = fmt.Sprintf(`
              <p style="margin:0 0 8px;font-size:13px;line-height:20px;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Early-access code for Indie free for 3 months</p>
              <p style="margin:0 0 20px;font-size:22px;line-height:1.3;letter-spacing:1px;color:#171717;font-weight:600;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;">%s</p>`, escaped)
	}

	footerNote := `<p style="margin:0;font-size:13px;line-height:21px;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Choose a plan that fits your team. Cancel anytime.</p>`
	if strings.TrimSpace(m.PromoCode) != "" {
		footerNote = `<p style="margin:0;font-size:13px;line-height:21px;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">After 3 months Indie is $15/month. Cancel anytime.</p>`
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s</title>
</head>
<body style="margin:0;padding:0;background:#F5F5F5;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background:#F5F5F5;padding:64px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="600" cellspacing="0" cellpadding="0" style="width:600px;max-width:100%%;background:#FFFFFF;border:1px solid #17171714;border-radius:12px;overflow:hidden;">
          <tr>
            <td style="padding:14px 24px;background:#FAFAFA;border-bottom:1px solid #17171714;">
              <p style="margin:0 0 4px;font-size:14px;line-height:1.4;color:#171717;font-weight:600;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">%s</p>
              <p style="margin:0;font-size:12px;line-height:1.4;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Saidloop &lt;updates@saidloop.com&gt;</p>
            </td>
          </tr>
          <tr>
            <td style="padding:32px 40px;">
              <table role="presentation" cellspacing="0" cellpadding="0" style="margin:0 0 20px;">
                <tr>
                  <td style="width:28px;height:28px;background:#F59E0B;border-radius:8px;text-align:center;vertical-align:middle;font-size:15px;line-height:28px;color:#FFFFFF;font-weight:800;font-family:Nunito,system-ui,sans-serif;">S</td>
                  <td style="padding-left:8px;font-size:17px;line-height:1.2;color:#3B2F2F;font-weight:800;font-family:Nunito,system-ui,sans-serif;">Saidloop</td>
                </tr>
              </table>
              <h1 style="margin:0 0 20px;font-size:26px;line-height:1.2;letter-spacing:-0.5px;color:#171717;font-weight:500;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Hi %s, your plan needs a subscription.</h1>
              <p style="margin:0 0 16px;font-size:15px;line-height:24px;color:#737373;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;"><strong>%s</strong> is on the %s plan. That plan now needs an active subscription.</p>
              <p style="margin:0 0 16px;font-size:15px;line-height:24px;color:#737373;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Your access stays on until <strong>%s</strong>. After that the workspace moves to Free (nothing is deleted).</p>%s
              <p style="margin:0 0 24px;">
                <a href="%s" style="display:inline-block;padding:12px 18px;background:#171717;color:#fff;text-decoration:none;border-radius:8px;font-size:14px;font-weight:500;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">%s</a>
              </p>
              %s
            </td>
          </tr>
          <tr>
            <td style="padding:18px 40px;border-top:1px solid #17171714;">
              <p style="margin:0 0 6px;font-size:12px;line-height:18px;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">You're getting this because you own a Saidloop workspace on a paid plan without a subscription.</p>
              <p style="margin:0;font-size:12px;line-height:1.4;color:#A3A3A3;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">Sent with Saidloop</p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, subject, subject, greeting, org, plan, deadline, promoBlock, pricingURL, ctaLabel, footerNote)
}
