# Foreign7

Tools for learning English through English: grab an unknown word the moment you see it,
read its Cambridge Dictionary entry, and keep it in a personal word list.

Select a word anywhere (browser, PDF, subtitles…) and press **Meta+S**. Foreign7 shows the
learner's definition with CEFR levels, example sentences and pronunciation, and saves the word.
The Turkish translation stays hidden until you ask for it.

![Word card with definitions, CEFR levels and examples](screenshot1.png)

<table>
  <tr>
    <td><img src="screenshot2.png" alt="Turkish translation revealed with the eye button"></td>
    <td><img src="screenshot3.png" alt="A word with many senses and levels"></td>
  </tr>
  <tr>
    <td align="center">Turkish translation behind the eye button</td>
    <td align="center">Every sense with its level, guide word and grammar</td>
  </tr>
</table>

## Projects

| Directory | What | Status |
|---|---|---|
| [`desktop/`](../desktop/) | KDE Plasma app (Python, PySide6) | working, v0.1 |
| [`api/`](../api/) | Word-list sync API (Go, PostgreSQL) | working, v0.1 |
| `mobile/` | Mobile app (Flutter) | planned |
| [`old/`](../old/) | Earlier version: terminal app with local LLM feedback (Go, Bubble Tea, Ollama) | archived |

See [`desktop/README.md`](../desktop/README.md) to install and use the desktop app.

## Dictionary content

Foreign7 is not affiliated with or endorsed by Cambridge University Press & Assessment.
It contains no dictionary data. Entries are fetched from
[Cambridge Dictionary](https://dictionary.cambridge.org) at runtime, one word at a time, only
when the user looks a word up, and are cached locally on that user's machine for personal use.
All dictionary content remains the property of its owners. Please respect the
[Cambridge terms of use](https://www.cambridge.org/about-us/terms-use/).

The screenshots show short excerpts of Cambridge Dictionary entries for illustration.

## License

The Foreign7 source code is released under the [MIT License](../LICENSE). The license covers
this project's code only, not content retrieved from third-party services.
