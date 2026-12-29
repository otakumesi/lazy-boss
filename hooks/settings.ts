import type { EngineInterface } from 'claude-code'

import type { Language } from '../types'

type Settings = { language: Language | null; askFirst: string[] | null; judge: 'haiku' | 'sonnet' }

const ASK_FIRST = [
  'deleting or overwriting anything that cannot be restored',
  'sending anything outside this computer: pushing, publishing, posting, messaging',
  'spending: paid services, or runs that cost a lot of money or time',
]

/** ~/.claude/lazy-boss/config.json, which the `lazy-boss` command writes. */
export async function readSettings($: EngineInterface): Promise<Settings> {
  try {
    const saved: unknown = JSON.parse(await $.fs.read(`${await $.env.get('HOME')}/.claude/lazy-boss/config.json`))
    const { language, askFirst, judge } = saved as Record<string, unknown>

    return {
      language: language === 'ja' || language === 'en' ? language : null,
      askFirst: Array.isArray(askFirst) && askFirst.length > 0 ? askFirst.map(String) : null,
      judge: judge === 'sonnet' ? 'sonnet' : 'haiku',
    }
  } catch {
    return { language: null, askFirst: null, judge: 'haiku' }
  }
}

/** Kana means Japanese, three words in a row English; a short "ok" tells nothing. */
export function languageOf(text: string): Language | null {
  if (/[\u3041-\u30ff]/.test(text)) {
    return 'ja'
  }

  return /[A-Za-z']+ [A-Za-z']+ [A-Za-z']+/.test(text) ? 'en' : null
}

/** When to go ahead and when to ask; null when the person wants to be asked every time. */
export function deciding(askFirst: string[] | null): string | null {
  if (askFirst?.includes('everything')) {
    return null
  }

  return `# Deciding and reporting (lazy-boss plugin, "Your call")
The user wants work to keep moving, and to review your choices afterwards instead of being asked about each one.
- When a choice comes up, go ahead with the option you recommend: what the project's documents or decision records say, or, where they say nothing, what best fits the project's goals.
- Always stop and ask before any of these, and before anything the project's instructions reserve for the user:
${(askFirst ?? ASK_FIRST).map(item => `  - ${item}`).join('\n')}
- While working, note each choice your instructions did not specify, including names, wording, visual style, structure and anything you left out. Skip details anyone would have done the same way.
- At the end of each task, list all of those choices. For each: where it came up, the options, what you chose, and why. If the project has a place for decision records, write them there as well.
Permission prompts and the user's or project's own instructions still take precedence. These rules only change when you stop to ask.`
}
