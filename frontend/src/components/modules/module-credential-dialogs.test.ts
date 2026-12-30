import { describe, expect, it } from "vitest"
import { formatModuleEnvSnippet } from "./module-credential-env"

describe("formatModuleEnvSnippet", () => {
  it("includes CHANNEL_ID and omits RABBITMQ_VHOST for the default vhost", () => {
    expect(
      formatModuleEnvSnippet({
        instance: "http-1",
        moduleType: "channel",
        username: "logos.channel.http-1",
        password: "secret-password",
        vhost: "/",
      }),
    ).toBe("CHANNEL_ID=http-1\nRABBITMQ_USER=logos.channel.http-1\nRABBITMQ_PASSWORD=secret-password")
  })

  it("includes FACTORY_ID and RABBITMQ_VHOST when non-default", () => {
    expect(
      formatModuleEnvSnippet({
        instance: "bob-1",
        moduleType: "factory",
        username: "logos.factory.bob-1",
        password: "secret-password",
        vhost: "logos-prod",
      }),
    ).toBe("FACTORY_ID=bob-1\nRABBITMQ_USER=logos.factory.bob-1\nRABBITMQ_PASSWORD=secret-password\nRABBITMQ_VHOST=logos-prod")
  })
})
