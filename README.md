![A boss asleep in a hammock between two terminals: one gets on with the work, the other has one question waiting](assets/hero.webp)

# lazy-boss

English | [日本語](README.ja.md)

**Semi-autonomous Claude Code, for lazy people.**

> "Your call. Bring me options. Wake me if you need me."

You don't need a whole software factory. You just want an easier life.

Claude makes the routine decisions and stops only when it needs you. You can see the questions from all your sessions in one list, each with options and a drafted reply.

Think of it as agents that use their own judgment, plus a **minimal Chief of Staff** that only carries messages. The agents cut down the decisions that reach you, and the Chief of Staff gathers what is left. It is not another agent running all the time: any session takes the role when you ask what is waiting. It never answers for you.

**[herdr](https://herdr.dev) is recommended for jumping between sessions.** It is a terminal multiplexer for coding agents, and with it jumping works the same way in any terminal, on your Mac and on servers. Without herdr, you can jump on your Mac in Otty, Terminal, iTerm2 or Ghostty, but only Otty has had much testing. Arranging sessions needs herdr. Everything else works without any of these.

The plugin is for Claude Code, and also installs in [Codex and the Antigravity CLI](#-codex-and-antigravity-experimental) as an experiment. If you use another agent, or don't want a plugin, you can [copy the instructions](#-without-the-plugin) and get part of it: your agent makes routine decisions and reports them, and asks with options and a draft reply. Collecting questions, jumping to sessions and notifications need the plugin.

## 😴 What changes

1. **"Your call."** Fewer questions. Claude goes ahead with the option it recommends, and at the end lists every choice it made: where, the options, what it chose and why. Press Tab to load that list into your prompt box, with an arrow (→) after each choice, and write after the arrow only where you want a change.
2. **"Bring me options."** Easy to answer. Anything left to you comes with options, a recommendation, the numbers that matter (such as cost or time), and a draft reply in your prompt box. Fill in the `{{blanks}}` and press Enter.
3. **"Wake me if you need me."** All in one place. Ask "what is waiting for me?" in any session to see the questions from all of them, on this Mac and on your ssh servers, even in sessions you have closed, and from Codex and Antigravity too, followed by the running sessions that are not waiting. While Claude works, one line above the prompt names the other sessions waiting for you. "Open the session about X" takes you there. In herdr, it can also arrange your sessions into spaces by the work they belong to. You can also get a notification once you stop typing for a while.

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

## 🧪 Codex and Antigravity (experimental)

You can also ask "what is waiting for me?" in Codex or the Antigravity CLI (`agy`), and "Your call" and "Bring me options" work there too. Only tried briefly, so expect rough edges.

**Codex**: install it, start a new session, and approve the plugin's hook in `/hooks`. Codex asks again after each update.

```
codex plugin marketplace add otakumesi/lazy-boss
codex plugin add lazy-boss@lazy-boss
```

**Antigravity**: install it, and start a new session.

```
agy plugin install https://github.com/otakumesi/lazy-boss
```

To set it up, type `$lazy-boss:init` in Codex. `/init` there is a different command.

To have Ctrl+G put the draft reply into the prompt box, start them like this, for example through an alias. The file is made when the first session starts with the plugin. When there is no draft, or the box is not empty, Ctrl+G opens your own editor. This imitates `$.prompt.fill`, which Claude Code mods use to write into the prompt box, through the external editor.

```
VISUAL=~/.claude/lazy-boss/draft codex
VISUAL="$EDITOR" EDITOR=~/.claude/lazy-boss/draft agy
```

- **The conversations it checks go to the company behind the agent you ask**: OpenAI for Codex, Google for Antigravity. That includes your Claude Code sessions.
- They run commands in a sandbox, which blocks saving the results, herdr and ssh. Allow `lazy-boss` to run outside it when asked.
- In Codex, no draft appears when it cannot tell which session the box belongs to, such as with two sessions in one folder.
- There is no need to copy AGENTS_EXAMPLE.md: the plugin gives the same instructions as a session starts.
- The line above the prompt, `/reply`, and correcting choices with Tab are in Claude Code only.

## 📋 Without the plugin

The first two lines, "Your call" and "Bring me options", are only instructions. Copy [AGENTS_EXAMPLE.md](AGENTS_EXAMPLE.md) into:

- **Claude Code**: `CLAUDE.md` in a project, or `~/.claude/CLAUDE.md` for all of them
- **Codex, Antigravity and other agents that read it**: `AGENTS.md`
- **claude.ai and other chats**: the custom instructions, or a project's instructions

Edit the list of things to ask about first as you like. The instructions are in English, but replies come in your language. Use either the plugin or this file, not both.

This way, the draft reply comes at the end of the message, for you to copy. Collecting from all sessions, opening them and notifications are not included.

## 🧰 What you need

| | Needed for |
| --- | --- |
| Claude Code, on a Mac | Everything. Built and tested with 2.1.358 |
| Codex or the Antigravity CLI, optional | Collecting their questions too. Checked with Codex 0.169.0 and Antigravity CLI 1.6.5 |
| `ssh <host>` without typing a password | Collecting from a server. The server can be Linux or Mac. Install the plugin there too if you want "Your call" and "Bring me options" on the server; what Claude must ask first and the language are copied from your Mac |
| [herdr](https://herdr.dev), recommended | Jumping straight to a session, on this Mac or on a server, and, when you ask from herdr, resuming closed sessions in a new tab of the space that holds the same work, or in a new space if there is none. If herdr is in a terminal not listed below, bring that terminal to the front yourself. Without herdr on a server, you get the `ssh` command to run instead. Tested with 0.7.3 and 0.8.0 |
| Otty, Terminal, iTerm2 or Ghostty | Without herdr: jumping straight to an open tab on this Mac, and resuming a closed session in the terminal you used last. With herdr: bringing it to the front. Otty 1.6.5 is the one in daily use; Terminal 2.15, iTerm2 3.7.11 and Ghostty 1.4.0 have only had a quick check. For those three, macOS may ask once whether to allow control of the app. Notifications come from Otty if it is open, otherwise from Script Editor |

Collecting questions, draft replies, the list of choices and notifications need none of these apps.

## ⌨️ Commands

- `/reply` brings the last draft back; `/reply off` stops drafts, and `/reply on` starts them again
- "Put X on hold" keeps a session or project out of the list until you say "take X off hold"
- "Arrange my sessions" finds herdr spaces that mix different pieces of work and proposes how to split them. Nothing moves until you agree, and the sessions keep running. "What's waiting for me?" also asks, once, when it finds a mixed space

## 🔍 What it reads and writes

- It reads the session logs under `~/.claude/projects`, and finds questions by their wording, in English and Japanese. Claude then checks each one. Sessions that a script started, such as with `claude -p`, are left out.
- If you use Codex or the Antigravity CLI (`agy`), it also reads their session logs of the last 30 days, under `~/.codex` and `~/.gemini/antigravity-cli`, on this Mac and on your servers. It changes nothing there, and leaves out sessions that a script or another agent started. Whether one of them is waiting for a permission can be told only in herdr.
- It checks `~/.claude/sessions` to see which sessions are running.
- For the line above the prompt, it keeps the titles of waiting sessions in `~/.claude/lazy-boss/waiting.json`, and refreshes them every 5 minutes while Claude works. A session that needs no reply can slip in.
- When Claude finishes an answer whose wording shows no question, Haiku judges once whether it needs you. `lazy-boss judge sonnet` switches to Sonnet, which misses fewer but uses about 20 times as much. The model gets up to the last 3,000 characters of that answer, and this adds a little to your Claude usage. Answers it did not see are judged by the session you ask what is waiting. The results are kept in `~/.claude/lazy-boss/judged/`.
- Your settings stay in `~/.claude/lazy-boss/config.json`. The IDs of the sessions that your servers listed are kept beside it in `listed.json`. When Claude reads a conversation on a server, one of these IDs is all it sends there.
- If you choose a server, a helper program is copied to `~/.claude/lazy-boss/` there. Session titles and possible questions come back over ssh. To check whether one is still waiting, Claude also reads the last few messages of that session.
- If you turn notifications on, a LaunchAgent checks every 15 minutes, without using Claude. You get one notification after 30 minutes without typing in any session, and at most one every 3 hours while you are typing.

Before uninstalling, ask Claude to run `lazy-boss notify off`, then delete `~/.claude/lazy-boss`.

## 🔨 Build

`./build.sh` needs Go 1.27 or later. It runs the tests and writes the programs to `dist/`.

## 📄 License

[MIT](LICENSE)
