export interface IssuedSecret {
  instance: string
  moduleType: string
  username: string
  password: string
  vhost: string
}

export function formatModuleEnvSnippet(secret: IssuedSecret): string {
  const idVar = secret.moduleType === "factory" ? "FACTORY_ID" : "CHANNEL_ID"
  const lines = [
    `${idVar}=${secret.instance}`,
    `RABBITMQ_USER=${secret.username}`,
    `RABBITMQ_PASSWORD=${secret.password}`,
  ]
  if (secret.vhost && secret.vhost !== "/") {
    lines.push(`RABBITMQ_VHOST=${secret.vhost}`)
  }
  return lines.join("\n")
}
