package main

import "testing"

func TestAskIn(t *testing.T) {
	for text, want := range map[string]bool{
		"進めてよいですか？":                           true,
		"済みました。\n```reply\nはい\n```":           true,
		"```\n例\n```\n進めてよいですか？\n```\n例\n```": true,
		"## 判断してほしいこと\n\nなし。\n終わりです。":         false,
		"「決めていただくこと」に反映しました。":                 false,
		"`判断してほしいことの書き方.md` を読みました。":          false,
		"```\n教えてください。\n```\n以上です。":           false,
		"お返事をいただく必要はありません。":                   false,
		"よければ「公開して」と言ってください。":                 true,
		"困ったら言ってください。":                        false,
		"90%を超えたら動いている組を止めて、お返事を待ちます。":        false,
		"作業を止めて、お返事を待っています。":                  true,
		"問題がなければ進めます。お返事をお待ちします。":             true,
		"Should I go ahead?":                                                   true,
		"**Want me to push it?**":                                              true,
		"Let me know which one you prefer.":                                    true,
		"I am waiting for your approval.":                                      true,
		"There is no rush, but I need your decision.":                          true,
		"All done. No need to wait, nothing is waiting for you or your reply.": false,
		"Done. See https://example.com/?a=1 for more.":                         false,
		"## What changed?\n\nThe tests pass now.":                              false,
		"Let me know if you hit any problems.":                                 false,
		"Added `foo?` to the parser.":                                          false,
	} {
		if got := askIn(text) != ""; got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

func TestEnding(t *testing.T) {
	for text, want := range map[string]string{
		"done.\n\nThe push was blocked.\n\n```decisions\na\n\nb\n```": "The push was blocked.",
		"":         "",
		"one line": "one line",
	} {
		if got := ending(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}
