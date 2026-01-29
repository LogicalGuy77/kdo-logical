---
description: Report current context window usage in standard OpenCode format
agent: explore
subtask: false
---

Generate a plain-text context report following the exact structure below. Do not use code fences. Keep spacing and bullets as shown. Replace angle-bracket placeholders with actual numbers/estimates. Use ~ for approximations. Assume a 200,000 token budget unless a different limit is known.

Output only the report. Do not add a title, preamble, or commentary. Do not add trailing content after the final line.

Template to follow:

● Context Window Status

  - Token Budget: <budget> tokens
  - Tokens Used: ~<used> (<used_pct>%)
  - Tokens Remaining: ~<remaining> (<remaining_pct>%)

  Content Breakdown

  System instructions and tool definitions: ~<system_tokens> tokens
  - <top system items>
  - <top tool items>
  - <other guidance>

  Conversation history: ~<conversation_tokens> tokens
  - <turn count + key items>
  - <notable commands or snapshots>
  - <environment info if present>

  Files in context: <file_count> files
  - <list or “No files currently loaded”>

  Other content: ~<other_tokens> tokens
  - <misc content>

  Recommendations

  <health_summary_line>

  <next_steps_line>
  - <action 1>
  - <action 2>
  - <action 3>

  I'll proactively monitor context usage and suggest optimization strategies if usage exceeds 70%.

Guidance:

- Keep the heading `● Context Window Status` exactly.
- Indent bullets with two spaces as shown; use hyphen bullets for lists.
- Percentages should be one decimal if helpful, otherwise whole numbers.
- If a section has no items, state that explicitly (e.g., “No files currently loaded”).
- The recommendations section should start with a short health assessment (e.g., “✅ Excellent context health - You’re using less than 8% of your available context window.”) followed by concise next steps suited to the current usage level.
- If usage exceeds 70%, include concrete suggestions to free space; otherwise, emphasize there is room to load more content.
