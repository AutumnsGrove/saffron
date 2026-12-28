# Testing

Test first, three routes (happy, bad, sad). No sleeping, no network beyond `httptest`.

| Layer | Where |
|---|---|
| Server, settings, database, update signals | beside the code |
| Update watcher | `deploy/watcher/test.sh`, with fake `docker` and `curl` |
| Frontend logic | Vitest |
| Browser | Playwright with axe: arrives with the first real screen |
| Fuzz | every parser and validator, with seeds |

Coverage floors: set with the first package that decides safety.
