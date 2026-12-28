# Standards

The house standard is `homelab/docs/project-start.md` section 2. Only the local choices are here.

- Go: standard library first, `log/slog`, errors wrapped with `%w`, context first, deadlines on I/O.
- Frontend: Svelte 5 runes, TypeScript strict, plain CSS, no component library.
- 44 px targets, focus rings, reduced motion, state never by colour alone.
- Done means `make check` is green and the docs match.
