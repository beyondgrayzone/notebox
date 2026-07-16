/// <reference types="vite/client" />

declare const __APP_VERSION__: string
declare module '@fontsource/space-grotesk/300.css'
declare module '@fontsource/space-grotesk/400.css'
declare module '@fontsource/space-grotesk/500.css'
declare module '@fontsource/space-grotesk/600.css'
declare module '@fontsource/space-grotesk/700.css'
declare module '@fontsource/lora'
declare module 'turndown-plugin-gfm' {
  import TurndownService from 'turndown'
  export function gfm(service: TurndownService): void
  export function tables(service: TurndownService): void
  export function strikethrough(service: TurndownService): void
  export function taskListItems(service: TurndownService): void
  export function highlightedCodeBlock(service: TurndownService): void
}
