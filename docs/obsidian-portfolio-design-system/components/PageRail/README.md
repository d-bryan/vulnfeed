# PageRail

The long-form page layout: the title across all 12 columns, the body in 1 to 7, column 8 as a gap and a rail of facts in 9 to 12 (from 1024px of container width).

**Props**: `title` (node), `groups` (`[{heading, items | content}]`; `items` renders a stacked `KeyValueList`), `railExtra` (e.g. `AskAi`), `sticky` (short rails only: project, post), `railAfter` (stack the rail after the body on narrow screens, as the FAQ does), `label`, `children` (the body).

- 32px between rail items. A group with its own list takes an Inter `heading-sm` `ink` heading 8px above it, with no rule.
- A sticky rail sits 96px below the top; tall rails (resume, FAQ) scroll with the page.
- Never leave a `measure` column alone at the left of the container.
