declare module 'redoc/bundles/redoc.standalone.js' {
  export interface RedocRenderHandle {
    unmount?: () => void
  }

  export interface RedocInitOptions {
    hideDownloadButtons?: boolean
    disableTelemetry?: boolean
    router?: 'hash' | 'history'
    [key: string]: unknown
  }

  export function init(
    spec: unknown,
    options?: RedocInitOptions,
    element?: HTMLElement
  ): RedocRenderHandle

  export function RedocStandalone(props: Record<string, unknown>): unknown
  export function hydrate(
    spec: unknown,
    options?: RedocInitOptions,
    element?: HTMLElement
  ): Promise<void>
}
