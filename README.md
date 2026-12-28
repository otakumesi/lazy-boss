![A boss asleep in a hammock between two terminals: one gets on with the work, the other has one question waiting](assets/hero.webp)

# lazy-boss

English | [日本語](README.ja.md)

**Semi-autonomous Claude Code, for lazy people.**

> "Your call. Bring me options. Wake me if you need me."

You don't need a whole software factory. You just want an easier life.

Claude makes the routine decisions and stops only when it needs you. You can see the questions from all your sessions in one list, each with options and a drafted reply. It never answers for you.

**To jump straight to a session on a server, you need [herdr](https://herdr.dev)**, a terminal multiplexer for coding agents. On your Mac, herdr or any of these terminal apps does the same: Terminal, iTerm2, Ghostty or Otty. Without them you get a command to run instead. Everything else works without them.

The plugin is for Claude Code. If you use another agent, or don't want a plugin, you can [copy the instructions](#-without-the-plugin) and get part of it: your agent makes routine decisions and reports them, and asks with options and a draft reply. Collecting questions, jumping to sessions and notifications need the plugin.

## 😴 What changes

1. **"Your call."** Fewer questions. Claude goes ahead with the option it recommends, and at the end lists every choice it made: where, the options, what it chose and why. Press Tab to load that list into your prompt box, with an arrow (→) after each choice, and write after the arrow only where you want a change.
2. **"Bring me options."** Easy to answer. Anything left to you comes with options, a recommendation, the numbers that matter (such as cost or time), and a draft reply in your prompt box. Fill in the `{{blanks}}` and press Enter.
3. **"Wake me if you need me."** All in one place. Ask "what is waiting for me?" in any session to see the questions from all of them, on this Mac and on your ssh servers, even in sessions you have closed. "Open the session about X" takes you there. You can also get a notification once you stop typing for a while.

The first two are on **in every session** as soon as you install the plugin. Unless you change the list, Claude always asks before:

- deleting or overwriting anything that cannot be restored
- sending anything outside your computer: pushing, publishing, posting, messaging
- spending: paid services, or runs that cost a lot of money or time

These are instructions to Claude, not a lock. Claude Code's own permission prompts work as before, so keep them on for anything that must never happen.

## 🚀 Install

```
/plugin marketplace add otakumesi/lazy-boss
/plugin install lazy-boss@lazy-boss
/lazy-boss:init
```

`/lazy-boss:init` asks four things. Run it again to change any of them.

- where to collect from: local, or local + ssh
- what Claude must never do without asking ("everything" turns "Your call" off)
- notifications: on or off
- language: the one you write in, always English, or always Japanese

## 📋 Without the plugin

The first two lines, "Your call" and "Bring me options", are only instructions. Copy [AGENTS_EXAMPLE.md](AGENTS_EXAMPLE.md) into:

- **Claude Code**: `CLAUDE.md` in a project, or `~/.claude/CLAUDE.md` for all of them
- **Codex and other agents that read it**: `AGENTS.md`
- **claude.ai and other chats**: the custom instructions, or a project's instructions

Edit the list of things to ask about first as you like. The instructions are in English, but replies come in your language. Use either the plugin or this file, not both.

| | Plugin | AGENTS_EXAMPLE.md |
| --- | --- | --- |
| Goes ahead, and reports its choices | yes | yes |
| Asks with options and a recommendation | yes | yes |
| Draft reply | already in your prompt box | at the end of the message, to copy |
| Correcting a choice | press Tab, then write after its arrow | write it in your reply |
| Collecting from all sessions, opening them, notifications | yes | no |

## 🧰 What you need

| | Needed for |
| --- | --- |
| Claude Code, on a Mac | Everything. Built and tested with 2.1.358 |
| `ssh <host>` without typing a password | Collecting from a server. The server can be Linux or Mac. Install the plugin there too if you want "Your call" and "Bring me options" on the server; what Claude must ask first and the language are copied from your Mac |
| [herdr](https://herdr.dev), optional | Jumping straight to a session in herdr, on this Mac or on a server. Without it on the server, you get the `ssh` command to run instead. Tested with 0.7.3 and 0.8.0 |
| Terminal, iTerm2 or Ghostty, optional | Jumping straight to an open tab in that app on this Mac. macOS may ask once whether to allow control of the app. Tested with Terminal 2.15, iTerm2 3.7.11 and Ghostty 1.4.0 |
| Otty, a Mac terminal app, optional | Jumping straight to an open tab in Otty on this Mac, and resuming a closed session in a new tab. Without it, you get the command that resumes a closed session, and notifications come from Script Editor. Tested with 1.6.5 |

Collecting questions, draft replies, the list of choices and notifications need none of these apps.

## ⌨️ Commands

- `/reply` brings the last draft back; `/reply off` stops drafts, and `/reply on` starts them again
- "Put X on hold" keeps a session or project out of the list until you say "take X off hold"

## 🔍 What it reads and writes

- It reads the session logs under `~/.claude/projects`, and finds questions by their wording, in English and Japanese. Claude then checks each one.
- Your settings stay in `~/.claude/lazy-boss/config.json`.
- If you choose a server, a helper program is copied to `~/.claude/lazy-boss/` there. Session titles and possible questions come back over ssh. To check whether one is still waiting, Claude also reads the last few messages of that session.
- If you turn notifications on, a LaunchAgent checks every 15 minutes, without using Claude. You get one notification after 30 minutes without typing in any session, and at most one every 3 hours while you are typing.

Before uninstalling, ask Claude to run `lazy-boss notify off`, then delete `~/.claude/lazy-boss`.

## 🔨 Build

`./build.sh` needs Go 1.27 or later. It runs the tests and writes the programs to `dist/`.

## 📄 License

[MIT](LICENSE)
