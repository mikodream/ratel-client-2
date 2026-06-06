interface AppSettings {
  nickname?: string
  serverUrl?: string
  theme?: 'dark' | 'light'
}

export {}

declare global {
  interface Window {
    __RATEL_DESKTOP__?: boolean
    __RATEL_PLATFORM__?: 'darwin' | 'windows' | 'linux'
    __RATEL_DEFAULT_SETTINGS__?: AppSettings
    ratelWindow?: {
      close: () => Promise<unknown> | unknown
      minimize: () => Promise<unknown> | unknown
      toggleMaximize: () => Promise<unknown> | unknown
      startDrag: () => Promise<unknown> | unknown
    }
    windowClose?: () => Promise<unknown>
    windowMinimize?: () => Promise<unknown>
    windowToggleMaximize?: () => Promise<unknown>
    windowStartDrag?: () => Promise<unknown>
    loadAppSettings?: () => Promise<AppSettings>
    saveAppSettings?: (settings: AppSettings) => Promise<unknown>
  }
}
