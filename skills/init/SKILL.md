---
name: init
description: Sets up lazy-boss - where it collects waiting sessions from (local or ssh), notifications, what Claude must never do without asking, and the language. Use when the user wants to set lazy-boss up or change any of these.
---

Talk in the user's language. For a later change, do only the part it concerns.

1. **Look.** Check which of `otty` and `herdr` are installed. Read the `Host` names, without wildcards, from `~/.ssh/config` and the files it includes. Read `~/.claude/lazy-boss/config.json` if it is there. Connect to nothing yet.
2. **Ask**, the first four together with AskUserQuestion, marking what is set now:
   - **Where to collect from**: open the question with "Besides this Mac, collect waiting sessions from other machines too? Over ssh, the Claude Code sessions there can be collected as well. Questions in sessions you have closed are found too. If herdr is there, you can also jump straight to them." (in Japanese: 「返事を待っているセッションを、この Mac のほかからも集めますか？ ssh でつながるマシンなら、そこの Claude Code のセッションも集められます。閉じたセッションの質問も見つかります。herdr が入っていれば、その画面へ直接移動もできます。」). Offer local (this Mac only), or local + ssh. For ssh, let them pick from the hosts you found; leave out code-hosting ones such as github.com. Mark no option here as recommended: which machines to use is theirs to know. Say that choosing a host copies a small helper program to `~/.claude/lazy-boss/` there, and that session titles and questions are read over ssh.
   - **"Your call", except for what** (pick any): open the question with "When there is a choice, Claude will think it through, go ahead, and tell you at the end what it chose and why." (in Japanese: 「Claude は、選択肢があるとき自分で考えて進め、何をなぜ選んだかを最後に報告するようになります。」), then ask what it must always ask about first. Offer: deleting or overwriting what cannot be restored; sending anything outside this computer (push, publish, message); spending (paid services, costly runs); changing this computer (installing software, system settings). Recommend the first three. Say that they can write their own, or "everything" to be asked about every choice.
   - **Notifications**: on or off? On means one macOS notification after 30 minutes without typing in any session, and at most one every 3 hours while typing.
   - **Language**: open the question with "When Claude asks you something, it will also draft your reply. Which language should the drafts and notifications be in?" (in Japanese: 「Claude は、質問するときに、あなたの返事の下書きも書いてくれるようになります。下書きと通知は、どの言語で書いてほしいですか？」). Offer: the language they write in (recommended), English, or Japanese.
   Then ask a fifth, by itself since AskUserQuestion takes four at a time:
   - **Which model looks for questions**: open it with "When Claude finishes without a clear question, a model checks once whether it still needs you. Which one?" (in Japanese: 「Claude の答えに、はっきりした質問がないとき、あなたの返事や作業が要るかどうかを、モデルが1回だけ確かめます。どちらに任せますか？」). Offer Haiku (recommended: uses very little) and Sonnet (misses fewer, at about 20 times the usage of Haiku).
3. **Apply.**
   - `lazy-boss server add <host>` for each chosen host. It needs a login that works without a password prompt; if it fails, show the error and carry on without that host. If it prints that the plugin is not installed there, tell the user to install it on that host too, since asking and deciding happen where the session runs.
   - `lazy-boss ask-first "<thing>" "<thing>"` with every thing they picked or wrote, `lazy-boss ask-first default` for exactly the recommended three or none, or `lazy-boss ask-first everything`. It takes effect in new sessions. This, `language` and `judge` are copied to every chosen host; if one fails, say that the host still has its old settings.
   - `lazy-boss language auto`, `en` or `ja`.
   - `lazy-boss judge haiku` or `sonnet`. It takes effect from the next answer.
   - If notifications are on, `lazy-boss notify on`, then `lazy-boss notify test`, and ask whether it appeared. If it did not: System Settings > Notifications must allow Otty, or Script Editor when Otty is not in use, and Otty also needs `notification-foreground = "always"` to show it while in front.
4. **Finish.** Run `lazy-boss setup-done`, so `list` stops suggesting it.
5. **Report** with the `lazy-boss:status` skill. Close by telling the user they can ask "what is waiting for me?" (返事待ちは？) in any session, and change these choices with `/lazy-boss:init`. If herdr is installed, add that "arrange my sessions" (セッションを整理して) sorts them into herdr spaces by the work they belong to.
