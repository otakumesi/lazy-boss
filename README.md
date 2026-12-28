# lazy-boss

**Semi-autonomous Claude Code, for lazy people.**

> "Your call. Bring me options. Wake me if you need me."

Claude decides what it can and keeps going. It stops only for what it must not do alone. When it does stop, the question comes to you, from whichever session it is in, with the options, a recommendation and a reply already drafted.

The answer is still yours to give.

The full plugin is for Claude Code. Don't want a plugin, or use another agent? [Copy the instructions](#without-the-plugin) instead.

## What changes

1. **"Your call."** Fewer questions. Claude goes ahead with the option it recommends, and at the end lists every choice it made: where, the options, what it chose and why. Press Tab and write only the ones you want changed.
2. **"Bring me options."** Easy ones. What is left to you comes with options, a recommendation, the numbers that settle it, and a draft reply in your prompt box. Fill in the `{{blanks}}` and press Enter.
3. **"Wake me if you need me."** All in one place. Ask "what is waiting for me?" in any session to see the questions from all of them, on this Mac and on your ssh servers. "Open the session about X" takes you there, and a notification can tell you when your hands are free.

**The first two start as soon as you install it, in every session.** Until you choose otherwise, Claude asks before:

- deleting or overwriting anything that cannot be restored
- sending anything outside your computer: pushing, publishing, posting, messaging
- spending: paid services, or runs that cost a lot of money or time

These are instructions to Claude, not a lock. Claude Code's own permission prompts work as before, so keep them on for anything that must never happen.

## Install

```
/plugin marketplace add otakumesi/lazy-boss
/plugin install lazy-boss@lazy-boss
/lazy-boss:init
```

`/lazy-boss:init` asks four things. Run it again to change any of them.

- where to collect from: local, or local + ssh
- what Claude must never do without asking ("everything" turns "Your call" off)
- notifications: on or off
- language: follow what you write in, English, or Japanese

## Without the plugin

The first two lines, "Your call" and "Bring me options", are only instructions. Copy [AGENTS_EXAMPLE.md](AGENTS_EXAMPLE.md) into:

- **Claude Code**: `CLAUDE.md` in a project, or `~/.claude/CLAUDE.md` for all of them
- **Codex and other agents that read it**: `AGENTS.md`
- **claude.ai and other chats**: the custom instructions, or a project's instructions

Edit the list of things to ask about first as you like. Use either the plugin or this file, not both.

| | Plugin | AGENTS_EXAMPLE.md |
| --- | --- | --- |
| Goes ahead, and reports its choices | yes | yes |
| Asks with options and a recommendation | yes | yes |
| Draft reply | already in your prompt box | at the end of the message, to copy |
| Correcting a choice | Tab, then write after the arrow | write it in your reply |
| Collecting from all sessions, opening them, notifications | yes | no |

## What you need

| | Needed for |
| --- | --- |
| Claude Code, on a Mac | Everything. Built and tested with 2.1.358 |
| `ssh <host>` without typing a password | Collecting from a server. The server can be Linux or Mac. Install the plugin there too for the first two |
| [herdr](https://herdr.dev), optional | **Jumping straight to a session in herdr, on this Mac or on a server.** Without it on the server, you get the `ssh` command to run instead. Tested with 0.7.3 and 0.8.0 |
| Otty, optional | Jumping straight to a terminal tab on this Mac. Without it, you get the command that resumes the session, and notifications come from Script Editor. Tested with 1.6.5 |

Collecting, drafts, decisions and notifications do not need herdr or Otty.

## Commands

- `/reply` brings the last draft back; `/reply off` stops drafts
- "Put X on hold" keeps a session or project out of the list until you take it off

## What it reads and writes

- It reads the session logs under `~/.claude/projects`, and finds questions by their wording, in English and Japanese. Claude then checks each one.
- Your settings stay in `~/.claude/lazy-boss/config.json`.
- If you choose a server, a helper program is copied to `~/.claude/lazy-boss/` there. Titles and questions come back over ssh, and Claude reads the ones it checks.
- If you turn notifications on, a LaunchAgent checks every 15 minutes, without using Claude. You get one notification after 30 minutes without typing in any session, and at most one every 3 hours while you are typing.
- It never replies to a session for you.

Before uninstalling, ask Claude to run `lazy-boss notify off`, then delete `~/.claude/lazy-boss`.

## 日本語

**怠惰な人のための、半自律的な Claude Code。**

> 「任せる。選択肢を持ってきて。要るときだけ起こして。」

Claude は自分で決められることは決めて進み、勝手にやってはいけないことでだけ止まります。止まったときは、どのセッションの問いでも、選択肢と勧めと返事の下書きを付けて、あなたに届けます。答えるのはあなたです。

plugin は Claude Code 用です。plugin を入れたくない人や、Codex などを使う人は、[AGENTS_EXAMPLE.md](AGENTS_EXAMPLE.md) の中身を `CLAUDE.md` や `AGENTS.md` に足すだけでも、「任せる」と「選択肢を持ってきて」は使えます。その場合、返事の下書きは入力欄には入らず、メッセージの最後にコピーできる形で出ます。全セッションから集める機能と通知は、plugin だけです。両方は入れず、どちらか一方にしてください。

1. **「任せる」（Your call）。** 聞かれる回数が減ります。 勧める選択肢で進め、何をどの選択肢からどう決めたかを、最後に一覧で返します。直したいものだけ書けば済みます。
2. **「選択肢を持ってきて」（Bring me options）。** 聞かれてもすぐ答えられます。 選択肢、勧め、決め手の数字が付き、返事の下書きが入力欄に入ります。
3. **「要るときだけ起こして」（Wake me if you need me）。** 1か所に集まります。 どのセッションからでも「返事待ちは？」で全部見え、「〇〇のセッションを開いて」でその画面へ移ります。手が空いたころの通知もできます。

1 と 2 は、入れた時点ですべてのセッションで始まります。初めは、元に戻せない削除や上書き、外に出すこと（push、公開、送信）、費用の大きいことの前に必ず聞きます。`/lazy-boss:init` で、この「聞かずにやってはいけないこと」、集める場所（ローカル / ローカル + ssh）、通知、言語を選べます。これは Claude への指示で、強制的に止める仕組みではありません。絶対に起きては困ることは、Claude Code の許可の確認で止めてください。

herdr のセッションへ直接移るには [herdr](https://herdr.dev) が要ります。サーバーのセッションへ移るときは、サーバーにも入れてください。集める、下書き、通知だけなら要りません。

## Build

`./build.sh` needs Go 1.27 or later. It runs the tests and writes the programs to `dist/`.

MIT License
