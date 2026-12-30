import { StateIndicator, type StateHint, type StateTone } from "./state-indicator"

const STATES: Record<string, { label: string; tone: StateTone; hint: StateHint }> = {
  verified: {
    label: "verified",
    tone: "ok",
    hint: {
      title: "Verified",
      body: "Authenticated with a per-instance RabbitMQ credential and a broker-validated AMQP user_id.",
    },
  },
  shared: {
    label: "shared",
    tone: "warn",
    hint: {
      title: "Shared account",
      body: "Authenticated using core's shared RabbitMQ user. Provision a per-instance credential before switching to strict mode.",
    },
  },
  unverified: {
    label: "unverified",
    tone: "warn",
    hint: {
      title: "Unverified SDK",
      body: "Connected without sending an AMQP user_id. Bump logos-golang-module-core before switching to strict mode.",
    },
  },
}

/**
 * Surfaces how a registered module authenticated over RabbitMQ on its latest
 * registration, using the same dot-and-label language as status and health.
 */
export function ModuleBrokerAuthBadge({
  brokerAuth,
  brokerUser,
  className,
}: {
  brokerAuth?: string | null
  brokerUser?: string | null
  className?: string
}) {
  if (!brokerAuth) {
    return <span className="text-sm text-muted-foreground">—</span>
  }
  const s = STATES[brokerAuth] ?? {
    label: brokerAuth,
    tone: "idle" as const,
    hint: { title: brokerAuth, body: "Unknown broker authentication state." },
  }
  const detail = brokerUser ? `RabbitMQ user: ${brokerUser}` : undefined
  return (
    <StateIndicator tone={s.tone} hint={{ ...s.hint, detail }} className={className}>
      {s.label}
    </StateIndicator>
  )
}
