---
name: status
description: Shows which Claude Code sessions, across all projects, are waiting for the user's reply, and opens one of them. Use when the user asks what is waiting for them or how all their sessions stand (返事待ちは？, セッション全体で今どうなってる？), asks to open or jump to another session (〇〇のセッションを開いて), or wants a waiting session put on hold. For the progress of the current project alone, answer directly.
allowed-tools: Bash(lazy-boss list), Bash(lazy-boss read *)
---

Answer in the user's language. Everything goes through the `lazy-boss` command.

## What is waiting

1. Run `lazy-boss list`. If it says `not set up`, end the report with one line telling the user that `/lazy-boss:init` sets where to collect from, notifications, what Claude must ask first, and the language.
2. The command matches phrases, so verify each row before showing it: read the end of its conversation with `lazy-boss read <first 8 characters>`, one session per call; it also reaches sessions on servers. Drop rows that ask nothing. Where a row asks for an approval or an action, check with read-only commands whether it is still needed. Done when every row is confirmed, dropped, or marked "unverified".
3. Report, in this order:
   - **Waiting**: what to decide, the options, what that session recommends, how long it has waited, the session's title and first 8 characters of its ID, and a draft reply
   - **Contradictions**: where a session's claim and the real files or systems disagree
   - **On hold**: one line
   - Anything `not fully checked`, such as a server that did not answer

A long wait may be deliberate. Ask only whether to keep it in the list, put it on hold, or drop it because it needs no reply, then record the answer: `lazy-boss hold <project folder or ID> "<reason>"`, or `lazy-boss done <ID>` when no reply is needed any more. `unhold` when the reason is gone.

The user answers in the session that asked. Say so beside each draft, and offer to open the session; approvals and decisions are theirs to type there. When they answer a waiting question here, that session has not heard it: leave its work to it, give their answer back as text to send there, and offer to open it.

## Open a session

`lazy-boss open <first 8 characters>` switches the user's screen, so run it when they ask to go there. `-n` only says where the session is. When it prints a command or a terminal instead of switching, pass that on.
