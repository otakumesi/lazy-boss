import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'

const ANSWER = [
  'どちらで進めますか?',
  '',
  '```reply',
  '1. {{A / B}} で進めてください',
  '2. 期限は {{いつ}} まで',
  '```',
].join('\n')

const DRAFT = '1. {{A / B}} で進めてください\n2. 期限は {{いつ}} まで\nほか: なし'

const PANE = {
  plugin: 'lazy-boss',
  component: 'Pane',
  requestId: 'lazy-boss',
  props: {
    title: '返信の下書き',
    isFocused: true,
    bodyColumns: 60,
    placement: 'dock',
    scroll: { offset: 0, bodyRows: 20 },
    view: {},
  },
} as const

const DONE = { durationMs: 1, isAborted: false, turnId: 't1', reason: 'answer' } as const

test('an empty prompt box takes the draft, cursor on the first blank', async ($, on) => {
  const fills: { text: string; cursor?: number }[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', (_, e) => {
    fills.push({ text: e.text, cursor: e.cursor })

    return { isFilled: true }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: ANSWER })

  expect(fills).toEqual([{ text: DRAFT, cursor: 3 }])
})

test('a box the person is typing in is kept; the draft goes to the pane', async ($, on) => {
  const opened: string[] = []
  let filled = 0
  on('prompt.read', () => ({ value: { text: 'half typed', cursor: 10 } }))
  on('prompt.fill', () => {
    filled += 1

    return { isFilled: true }
  })
  on('ui.open', (_, e) => {
    opened.push(e.id)

    return { value: { isPlaced: true } }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: ANSWER })

  expect(filled).toBe(0)
  expect(opened).toEqual(['lazy-boss'])

  for (const surface of ['terminal', 'desktop', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect((await ui.find({ key: 'reply' }))?.props.value).toBe(DRAFT)
    await ui.unmount()
  }
})

test('Enter in the pane sends the filled reply and closes the pane', async ($, on) => {
  const sent: string[] = []
  const closed: string[] = []
  on('prompt.read', () => ({ value: { text: 'half typed', cursor: 10 } }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('ui.close', (_, e) => {
    closed.push(e.id)

    return { value: undefined }
  })
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))
  const clock = mock.clock(on)

  await $.turn.complete({ ...DONE, answer: ANSWER })
  const ui = await $.ui.mount({ ...PANE, surface: 'desktop' })
  await ui.input({ key: 'reply', text: '1. A で進めてください\n2. 期限は金曜 まで' })
  await ui.unmount()
  // send() hands the prompt off without waiting; let it land.
  await clock.settle()

  expect(sent).toEqual(['1. A で進めてください\n2. 期限は金曜 まで'])
  expect(closed).toContain('lazy-boss')
})

test('a message with no reply block leaves the box alone', async ($, on) => {
  let filled = 0
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', () => {
    filled += 1

    return { isFilled: true }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: 'できました。' })

  expect(filled).toBe(0)
})

test('the transcript shows a note in place of the reply block', async ($, on) => {
  let drawn = ''
  on('ui.render', ($, e) => {
    if (e.component === 'AssistantMessage') {
      drawn = e.props.text
    }
    const { Text } = $.ui.resolve(e)

    return <Text>engine</Text>
  })

  for (const surface of ['terminal', 'desktop', 'mobile'] as const) {
    drawn = ''
    const ui = await $.ui.mount({
      plugin: 'lazy-boss',
      component: 'AssistantMessage',
      surface,
      props: { text: ANSWER, isFirstOfReply: true },
    })
    expect(drawn).toContain('どちらで進めますか?')
    expect(drawn).toContain('返信の下書きは入力欄へ')
    expect(drawn).not.toContain('```reply')
    expect(drawn).not.toContain('{{A / B}}')
    await ui.unmount()
  }
})

test('a message without a reply block is drawn as it is', async ($, on) => {
  let drawn = ''
  on('ui.render', ($, e) => {
    if (e.component === 'AssistantMessage') {
      drawn = e.props.text
    }
    const { Text } = $.ui.resolve(e)

    return <Text>engine</Text>
  })

  const ui = await $.ui.mount({
    plugin: 'lazy-boss',
    component: 'AssistantMessage',
    surface: 'terminal',
    props: { text: '```ts\nconst a = 1\n```', isFirstOfReply: true },
  })
  expect(drawn).toBe('```ts\nconst a = 1\n```')
  await ui.unmount()
})

test('the streaming reply fence draws as one dim line in the terminal', async $ => {
  const ui = await $.ui.mount({
    plugin: 'lazy-boss',
    component: 'CodeBlock',
    surface: 'terminal',
    props: { language: 'reply', source: '1. {{A / B}} で', isClosed: false },
  })
  expect((await ui.find({ type: 'Text' }))?.text).toBe('↳ 返信の下書きを書いています…')
  await ui.unmount()
})

test('a draft that already ends in a ほか line gets no second one', async ($, on) => {
  const fills: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)

    return { isFilled: true }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({
    ...DONE,
    answer: '削除しますか?\n\n```reply\n1. 削除は {{はい / いいえ}}\nほか：特になし\n```',
  })

  expect(fills).toEqual(['1. 削除は {{はい / いいえ}}\nほか：特になし'])
})

const DECIDED_ANSWER = [
  'メモCLIを作りました。',
  '',
  '```decisions',
  '- 保存先を ~/.memo/ にした',
  '- ⚠ 既存の notes.md を上書きした',
  '```',
].join('\n')

const TYPED = { kind: 'composer' } as const

const OFFERED = '- 保存先を ~/.memo/ にした → \n- ⚠ 既存の notes.md を上書きした → \nほか: なし'

test('decisions alone wait as the empty box suggestion, not in the box', async ($, on) => {
  const suggested: string[] = []
  let filled = 0
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', () => {
    filled += 1

    return { isFilled: true }
  })
  on('prompt.suggest', (_, e) => {
    suggested.push(e.text)

    return { isShown: true }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })

  expect(filled).toBe(0)
  expect(suggested).toEqual([OFFERED])
})

test('the engine guess is held back while decisions wait', async ($, on) => {
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  const engine = await $.prompt.suggest({ text: 'run the tests', origin: { kind: 'suggestion' } })

  expect(engine.isShown).toBe(false)
})

test('only the corrected decision is sent; untouched lines are dropped', async ($, on) => {
  const sent: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  await $.prompt.submit({ text: '- 保存先を ~/.memo/ にした → ~/Documents/memo にして\n- ⚠ 既存の notes.md を上書きした → \nほか: なし', wait: true, origin: TYPED })

  expect(sent).toEqual(['- 保存先を ~/.memo/ にした → ~/Documents/memo にして'])
})

test('a draft sent untouched says all decisions stand; a new prompt passes as typed', async ($, on) => {
  const sent: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  await $.prompt.submit({ text: OFFERED, wait: true, origin: TYPED })
  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  await $.prompt.submit({ text: '次はテストを書いて', wait: true, origin: TYPED })

  expect(sent).toEqual(['（自分で決めてくれたことは全部そのままで OK）', '次はテストを書いて'])
})

test('the transcript lists the decisions in place of their block', async ($, on) => {
  let drawn = ''
  on('ui.render', ($, e) => {
    if (e.component === 'AssistantMessage') {
      drawn = e.props.text
    }
    const { Text } = $.ui.resolve(e)

    return <Text>engine</Text>
  })

  const ui = await $.ui.mount({
    plugin: 'lazy-boss',
    component: 'AssistantMessage',
    surface: 'mobile',
    props: { text: DECIDED_ANSWER, isFirstOfReply: true },
  })
  expect(drawn).toBe(
    'メモCLIを作りました。\n\n**自分で決めたこと**（直したいものだけ Tab か /reply で返信）\n- 保存先を ~/.memo/ にした\n- ⚠ 既存の notes.md を上書きした',
  )
  await ui.unmount()
})

test('a background notice between turns leaves the draft waiting for the person', async ($, on) => {
  const sent: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  await $.prompt.submit({ text: 'mods reloaded', wait: true, origin: { kind: 'task-notification' } })
  await $.prompt.submit({ text: OFFERED, wait: true, origin: { kind: 'sdk' } })

  expect(sent).toEqual(['mods reloaded', '（自分で決めてくれたことは全部そのままで OK）'])
})

test('a meta prompt or another plugin leaves the draft; an unstamped one answers it', async ($, on) => {
  const sent: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: DECIDED_ANSWER })
  await $.prompt.submit({ text: 'idle', wait: true, isMeta: true, origin: { kind: 'unclassified' } })
  await $.prompt.submit({ text: 'other', wait: true, origin: { kind: 'plugin', name: 'other-mod' } })
  await $.prompt.submit({ text: OFFERED, wait: true, origin: { kind: 'unclassified' } })

  expect(sent).toEqual(['idle', 'other', '（自分で決めてくれたことは全部そのままで OK）'])
})

test('an English question gets English words', async ($, on) => {
  const fills: string[] = []
  const toasts: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)

    return { isFilled: true }
  })
  on('ui.toast', (_, e) => {
    toasts.push(e.text)

    return { value: undefined }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: 'Which one?\n\n```reply\nUse {{A / B}}\n```' })

  expect(fills).toEqual(['Use {{A / B}}\nAnything else: none'])
  expect(toasts).toEqual(['Draft reply is in the prompt box. 1 to fill in. Ctrl+G opens your editor'])
})

test('English decisions sent untouched say so in English', async ($, on) => {
  const sent: string[] = []
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.suggest', () => ({ isShown: true }))
  on('prompt.submit', (_, e) => {
    sent.push(e.text)

    return { text: e.text }
  })
  on('turn.complete', (_, e) => ({ text: e.answer }))

  await $.turn.complete({ ...DONE, answer: 'Done.\n\n```decisions\n- Saved to ~/.memo/\n```' })
  await $.prompt.submit({ text: '- Saved to ~/.memo/ → \nAnything else: none', wait: true, origin: TYPED })

  expect(sent).toEqual(['(Everything you decided stands.)'])
})

const ASKED = { ...DONE, answer: 'OK?\n\n```reply\nOK\n```' } as const

function filling(on: On, config?: object) {
  const fills: string[] = []
  on('env.get', () => ({ value: '/home/me' }))
  on('fs.read', () => {
    if (config === undefined) {
      throw new Error('no file')
    }

    return { value: JSON.stringify(config) }
  })
  on('prompt.read', () => ({ value: { text: '', cursor: 0 } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)

    return { isFilled: true }
  })
  on('prompt.submit', (_, e) => ({ text: e.text }))
  on('turn.complete', (_, e) => ({ text: e.answer }))

  return fills
}

test('the words follow the language the person last wrote in', async ($, on) => {
  const fills = filling(on)

  await $.prompt.submit({ text: '進めてください', wait: true, origin: TYPED })
  await $.turn.complete(ASKED)
  await $.prompt.submit({ text: 'ok', wait: true, origin: TYPED })
  await $.turn.complete(ASKED)
  await $.prompt.submit({ text: 'now write the tests', wait: true, origin: TYPED })
  await $.turn.complete(ASKED)

  expect(fills).toEqual(['OK\nほか: なし', 'OK\nほか: なし', 'OK\nAnything else: none'])
})

test('a language that was set wins', async ($, on) => {
  const fills = filling(on, { language: 'en' })

  await $.prompt.submit({ text: '進めてください', wait: true, origin: TYPED })
  await $.turn.complete(ASKED)

  expect(fills).toEqual(['OK\nAnything else: none'])
})

const COMPOSE = { model: 'claude-test', promptModel: 'claude-test', surfaces: [], tools: [], outputStyle: null, traits: [] }

for (const [name, config, wanted, unwanted] of [
  ['no settings: ask before what is hard to undo', undefined, 'cannot be restored', undefined],
  ['a list that was set replaces it', { askFirst: ['changing the database'] }, '  - changing the database', 'cannot be restored'],
  ['everything: no word about going ahead', { askFirst: ['everything'] }, '# Reply drafts', '# Deciding'],
] as const) {
  test(name, async ($, on) => {
    filling(on, config)
    on('prompt.compose', () => ({ sections: [{ id: 'base', text: 'base', scope: 'session' }] }))

    const { sections } = await $.prompt.compose(COMPOSE)

    expect(sections.map(section => section.id)).toEqual(['base', 'lazy-boss:instructions'])
    expect(sections[1]?.text).toContain(wanted)
    if (unwanted !== undefined) {
      expect(sections[1]?.text).not.toContain(unwanted)
    }
  })
}

const ROW = {
  plugin: 'lazy-boss',
  component: 'AbovePrompt',
  props: {
    hasSurvey: false,
    isCollapsed: false,
    isWorking: true,
    maxRows: 10,
    bodyColumns: 100,
    scroll: { offset: 0, bodyRows: 10 },
    view: {},
  },
} as const

test('while Claude works, the other sessions waiting for a reply are shown', async ($, on) => {
  const runs: string[] = []
  const found = ['自分', '一', '二', '三', '四'].map((name, i) => ({ id: `s${i}`, name }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)

    return <Text>engine</Text>
  })
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.id', () => ({ value: 's0' }))
  on('command.register', () => ({ value: { command: 'reply' } }))
  on('process.run', (_, e) => {
    const args = e.argv.slice(1).join(' ')
    if (args !== 'waiting') {
      return { value: { exitCode: 0, stdout: 'false', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    runs.push(args)

    return { value: { exitCode: 0, stdout: JSON.stringify(found), stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
  })
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  on('turn.complete', (_, e) => ({ text: e.answer }))
  const clock = mock.clock(on)
  const shown = async (props: object) => {
    const ui = await $.ui.mount({ ...ROW, props: { ...ROW.props, ...props }, surface: 'terminal' })
    const text = (await ui.find({ type: 'Text' }))?.text
    await ui.unmount()

    return text
  }

  await $.session.start({ cwd: '/', surface: 'terminal', isInteractive: true })
  await $.turn.start({ text: 'go', turnId: 't1' })
  await clock.settle()

  expect(runs).toEqual(['waiting'])
  expect(await shown({})).toBe('4 waiting for your reply: 一, 二, 三 and 1 more')
  expect(await shown({ isWorking: false })).toBe('engine')
  expect(await shown({ hasSurvey: true })).toBe('engine')

  await clock.advance(5 * 60_000)
  expect(runs.length).toBe(2)
  await $.turn.complete({ ...DONE, answer: 'done' })
  await clock.advance(20 * 60_000)
  expect(runs.length).toBe(2)
})

test('an answer with no question phrase is judged by a small model, once', async ($, on) => {
  const noted: string[] = []
  const judged: unknown[] = []
  let worth = 'true'
  let reply = 'Yes.'
  let settings = '{}'
  on('env.get', () => ({ value: '/home/me' }))
  on('fs.read', () => ({ value: settings }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.id', () => ({ value: 's0' }))
  on('command.register', () => ({ value: { command: 'reply' } }))
  on('turn.complete', (_, e) => ({ text: e.answer }))
  on('process.run', (_, e) => {
    if (e.argv[1] === 'judged') {
      noted.push(e.argv.slice(1).join(' '))
    }

    return { value: { exitCode: 0, stdout: worth, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
  })
  on('model.complete', (_, e) => {
    judged.push(e.model)

    return { value: { isAnswered: true, text: reply, usage: { input_tokens: 1, output_tokens: 1, cache_read_input_tokens: 0, cache_creation_input_tokens: 0 } } }
  })
  const clock = mock.clock(on)
  const finish = async (isInteractive: boolean) => {
    await $.session.start({ cwd: '/', surface: 'terminal', isInteractive })
    await $.turn.complete({ ...DONE, answer: 'The push was blocked.' })
    await clock.settle()
  }

  await finish(true)
  expect(judged).toEqual(['haiku'])
  expect(noted.length).toBe(1)
  expect(noted[0]).toMatch(/^judged s0 yes \d+$/)

  reply = 'no'
  await finish(true)
  expect(noted[1]).toMatch(/^judged s0 no \d+$/)

  reply = 'I cannot tell'
  await finish(true)
  expect(noted.length).toBe(2)

  settings = '{"judge":"sonnet"}'
  await finish(true)
  expect(judged).toEqual(['haiku', 'haiku', 'haiku', 'sonnet'])

  worth = 'false'
  await finish(true)
  await finish(false)
  expect(judged.length).toBe(4)
})
