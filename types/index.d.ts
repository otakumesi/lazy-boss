/** A reply draft as Claude wrote it, {{blanks}} left in. */
export type ReplyDraft = string

/** A session that seems to wait for the person's reply, as `lazy-boss waiting` prints it. */
export type Waiting = { id: string; name: string }

export type Language = 'en' | 'ja'

declare module 'claude-code' {
  interface PluginState {
    'lazy-boss': {
      /** The last reply draft; null when none waits. */
      draft: ReplyDraft | null
      /** The draft's decision lines (`- … →`), as offered; empty when none wait. */
      review: string[]
      /** Whether Claude is asked to write reply drafts. */
      isOn: boolean
      /** The language the person writes in, or set; null until known. */
      language: Language | null
      /** The other sessions waiting for a reply, newest first. */
      waiting: Waiting[]
    }
  }
}
