# Changelog

What changed in this fork, newest first. It starts from [group-a-study/q2-pocket](https://github.com/group-a-study/q2-pocket) v1.20; for anything before that, see the original's history.

## v1.20.3 (2026-12-21)

- Ad checks wait while you're using Pocket's page on the Q2, and start about a minute after you stop. After 10 minutes of waiting the check goes ahead anyway. The download says it's waiting.
- Shows refresh one at a time in the background, 3 seconds apart, starting with the one that has waited longest. **Refresh All** still runs at full speed.

## v1.20.2 (2026-12-21)

- New setting, **Ads & Sponsors → Episodes Per Show**: keep each show's newest 500, 100, 50, 10, 3 or 1 episodes in Pocket's lists. It starts at 500, as before. Fewer leaves the Q2 more memory.
- Downloaded episodes always stay, however old. After you pick a larger number, older episodes come back as each show refreshes.

## v1.20.1 (2026-12-21)

- The Podcasts list shows every show. It used to stop at the 50th.
- A long Podcasts list no longer reloads every 2 seconds while shows are loading, the likely cause of the Q2 freezing as you scrolled it.
