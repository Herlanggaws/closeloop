import Link from "next/link";
import { CodeBlock } from "@/components/MarketingProse";

type DocsSentryLinkSectionProps = {
  /** Web docs mention automatic lastEventId; mobile docs focus on user id + time. */
  variant: "web" | "mobile";
};

export function DocsSentryLinkSection({ variant }: DocsSentryLinkSectionProps) {
  return (
    <>
      <h2>Link reports to Sentry errors</h2>
      <p>
        Connect Sentry in{" "}
        <Link href="/app/settings/integrations">Integrations → Sentry</Link> so each report can show
        the related error, stack frames, and a deep link in report detail and MCP context.
      </p>
      <ol>
        <li>
          In Sentry, create an <strong>Internal Integration</strong> (Settings → Developer Settings
          → Custom Integrations) with read-only scopes <code>org:read</code>,{" "}
          <code>project:read</code>, and <code>event:read</code>.
        </li>
        <li>
          In Saidloop Integrations → Sentry, enter your org and project slugs, paste the token,
          and choose US, EU, or a custom Sentry base URL.
        </li>
        <li>
          Use the <strong>same user id</strong> in Saidloop <code>identify()</code> and in Sentry{" "}
          <code>setUser()</code>. Reports without a Sentry event id are matched by user id and
          report time; those matches are labeled <strong>Probable</strong> in the UI.
        </li>
      </ol>
      {variant === "web" ? (
        <>
          <p>
            On the web, the widget reads <code>Sentry.lastEventId()</code> when the user sends a
            report, so crashes and captured errors link directly when Sentry is on the page.
          </p>
          <CodeBlock>{`Saidloop.identify("user_42", "user@example.com");
Sentry.setUser({ id: "user_42" });`}</CodeBlock>
        </>
      ) : (
        <>
          <p>
            Native mobile SDKs do not send a Sentry event id yet. Call{" "}
            <code>Saidloop.identify(userId: …)</code> after sign-in and set the same id on your Sentry
            user so user-time matching can find recent errors.
          </p>
          <CodeBlock>{`// Android (Kotlin)
Saidloop.identify(userId = user.id)
// In your Sentry setup:
Sentry.setUser(User().apply { id = user.id })

// iOS (Swift)
Saidloop.identify(userId: user.id)
SentrySDK.setUser(User(userId: user.id))

// Flutter
Saidloop.identify(userId: user.id)
await Sentry.configureScope((scope) => scope.setUser(SentryUser(id: user.id)));`}</CodeBlock>
        </>
      )}
    </>
  );
}