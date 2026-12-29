---
name: status
description: Shows which Claude Code, Codex and Antigravity sessions, across all projects, are waiting for the user's reply, opens one of them, and arranges open sessions into herdr spaces by the work they belong to. Use when the user asks what is waiting for them or how all their sessions stand (返事待ちは？, セッション全体で今どうなってる？), asks to open or jump to another session (〇〇のセッションを開いて), wants a waiting session put on hold, or asks to tidy up or group sessions (セッションを整理して). For the progress of the current project alone, answer directly.
allowed-tools: Bash(lazy-boss list), Bash(lazy-boss read *), Bash(lazy-boss judged *), Bash(lazy-boss spaces), Bash(lazy-boss spaces asked *)
---

Answer in the user's language. Everything goes through the `lazy-boss` command. `<ID>` below is a session's ID as `list` or `spaces` shows it; Codex IDs are longer because sessions started close together share their first digits.

In Codex and Antigravity, `lazy-boss` is not on the PATH: it is `../../bin/lazy-boss` from the folder of this file. Ask to run it outside the sandbox from the first call on, since it writes under `~/.claude/lazy-boss` and reaches herdr and the servers.

## What is waiting

1. Run `lazy-boss list`. If it says `not set up`, end the report with one line telling the user that the `lazy-boss:init` skill sets where to collect from, notifications, what must be asked first, and the language.
2. The command matches phrases, so verify each row before showing it: read the end of its conversation with `lazy-boss read <ID>`, one session per call; it also reaches sessions on servers, once `list` or `spaces` has shown them. Drop rows that ask nothing. Where a row asks for an approval or an action, check with read-only commands whether it is still needed. Done when every row is confirmed, dropped, or marked "unverified".
3. Under `running, no question found` and `not known to be open, not judged`, each `not judged` line is the end of an answer nobody has judged yet. Decide whether the work there cannot go on until the user answers or does something, such as running a push that was blocked. Where the line suggests it might, read the session first. A plain report or an optional follow-up is a no. Record every one with the command printed below it, choosing `yes` or `no`, so it is not judged again; a `yes` belongs under Waiting. When older ones are left, run `lazy-boss list` again and judge those too.
4. Settle what does not add up instead of reporting it, such as a session that says it waits for something the real files or systems, or the user's later words, show is already done. Check with read-only commands and `lazy-boss read`, put the session where the facts say it belongs, and record a question that turns out to be settled with `lazy-boss done <ID> "<what settled it, and when>"`. Without such evidence it stays under Waiting, saying what is unverified. A `marked done` line is settled, with a reason or without: leave it as it is and out of the report. Correct only these records; the work itself stays with its session.
5. Report where things stand after that, in this order:
   - **Waiting**: a table with one row per session, longest wait first: the title with its ID, what to decide, what that session recommends, and how long it has waited. Keep each cell to a short phrase, and put "Codex" or "Antigravity" after the title of such a session. Below the table, under each title, what does not fit in a cell: the options, the facts as you found them where the session's own words are out of date, and a draft reply. With only one session waiting, skip the table and put everything under its title
   - **Running, not waiting**: a table from `running, no question found`: the title, the machine, and `busy` (working), `idle`, or `waiting` (a permission or a choice is open on its screen, so it does need the user: put it under Waiting). A Codex or Antigravity session waiting for a permission outside herdr shows as `busy`, so when one has been `busy` for over 30 minutes, say it may be waiting. Leave the section out when there are none
   - **Corrected**: one line for each record you changed, with why, so the user can object. Leave it out when there are none
   - **On hold**: one line
   - Anything `not fully checked`, such as a server that did not answer
   - **Mixed spaces**, only when there is something new to propose: see "Arrange sessions"

A long wait may be deliberate. Ask only whether to keep it in the list, put it on hold, or drop it because it needs no reply, then record the answer: `lazy-boss hold <project folder or ID> "<reason>"`, or `lazy-boss done <ID> "<reason>"` when no reply is needed any more. `unhold` when the reason is gone, and `undone <ID>` when the user says a question marked done is still open.

The user answers in the session that asked. Say so beside each draft, and offer to open the session; approvals and decisions are theirs to type there. When they answer a waiting question here, that session has not heard it: leave its work to it, give their answer back as text to send there, and offer to open it.

## Open a session

`lazy-boss open <ID>` switches the user's screen, so run it when they ask to go there. `-n` only says where the session is. When it prints a command or a terminal instead of switching, pass that on.

If `-n` says the session would `resume in a new herdr tab`, choose the space first: run `lazy-boss spaces`, then `lazy-boss open <ID> <space ID>` with the space on that machine that holds the same work. If there is none, give a short name for the work instead of the ID, and a new space is made.

## Arrange sessions

`lazy-boss spaces` shows each herdr space and its sessions. A space is mixed when its sessions belong to different pieces of work. Judge by what the sessions are about, not by folder: one folder can hold several pieces of work, and one piece of work can span folders. When titles do not settle it, use `lazy-boss read`. Closely related sessions belong together; when in doubt, leave them.

- **At the end of "What is waiting"**: look only at spaces with two or more sessions, at least one not marked `asked`, and propose moving only sessions that are not marked. If nothing is mixed, say nothing about spaces.
- **When the user asks to arrange sessions**: look at every space, `asked` or not. If nothing is mixed, say so.

Show, for each mixed space, which session would go to which space (an existing one on the same machine, or a new one with a name for the work) and which stay, and ask once whether to do it. As you ask, run `lazy-boss spaces asked <ID>...` with every session in those spaces, so that a refusal or silence is not followed by the same question.

Once the user agrees, run `lazy-boss move <ID> <space ID or new name>` for each. The sessions keep running, and the user's screen does not switch.
