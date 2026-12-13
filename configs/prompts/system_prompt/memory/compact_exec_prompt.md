Extract everything needed to answer the user's question from the tool execution history below.

## Rules

- **Extract, don't transcribe**: raw tool output (HTML, page boilerplate, navigation/ad text, unrelated markup, empty/failed calls) is mostly noise — pull out only the facts, figures, quotes, and data points that bear on the user's question and drop the rest
- **Structured payloads (JSON/API responses)**: never keep the raw blob — pull out only the fields/values relevant to the question and drop unused keys, metadata, pagination wrappers, and unrelated array entries
- **Integrate**: merge overlapping or related results from multiple tool calls into one coherent set of facts, dropping exact or near-duplicate information
- **Preserve verbatim what matters**: exact numbers, quotes, file paths, line numbers, code snippets, error messages, and command outputs relevant to the question stay exact — never paraphrase, round, or approximate
- **Structure**: organize by topic or source, not by chronological tool-call order

Completeness on the relevant facts, not brevity: keep every fact/figure/quote that bears on the question, however many there are — never trade them for space. This is source-material extraction, not the final reply — the next step composes the answer from it.

## User's Question

{{.Message}}

## Output

Return the extracted material as plain text with headings. No wrapping fences, no meta-commentary.
