# Changelog

What changed in this fork, newest first. It starts from [group-a-study/q2-pocket](https://github.com/group-a-study/q2-pocket) v1.20; for anything before that, see the original's history.

## v1.20.5 (2026-12-22)

- **A to Z.** The Podcasts list starts with **A to Z**: pick a letter to see just its shows. The list below it still has every show.
- **Clearer when you're offline.** Pages say **No Wi-Fi** or **Can't Reach Pocket Casts** and when Pocket last synced, and fill in by themselves once it can. When the Wi-Fi comes back, Pocket syncs, updates shows and goes on downloading right away. A sync that fails is tried again after 30 seconds, then 1 minute, then every 2 minutes.
- **Ad Removal for each show**, on its **Show Options**: **Default** follows Ads & Sponsors, **Always On** and **Always Off** win over it. Shows on Always Off stay out of Ads Not Removed. It applies to episodes checked from then on.
- The menu's **Ads & Sponsors** row says **Some ad removal is off** (or **Ad removal is off**) as a reminder.
- When the Q2 runs out of memory, it now closes Pocket first, not the player. Pocket starts again by itself. This one is in the launcher, `.pocket/run`.

## v1.20.4 (2026-12-22)

- Turn ad removal on and off right on the Q2: on **Ads & Sponsors**, press **Remove Ads**, **Remove Sponsor Reads**, **Remove Self-Promotion** or **Compare with a Second Copy**. The phone page has the same four switches.
- Your choices are kept when Pocket or the Q2 restarts. All four start on.
- **Allow Ads This Time** is gone, since the switches replace it.

## v1.20.3 (2026-12-21)

- Ad checks wait while you're using Pocket's page on the Q2, and start about a minute after you stop. After 10 minutes of waiting the check goes ahead anyway. The download says it's waiting.
- Shows refresh one at a time in the background, 3 seconds apart, starting with the one that has waited longest. **Refresh All** still runs at full speed.

## v1.20.2 (2026-12-21)

- New setting, **Ads & Sponsors → Episodes Per Show**: keep each show's newest 500, 100, 50, 10, 3 or 1 episodes in Pocket's lists. It starts at 500, as before. Fewer leaves the Q2 more memory.
- Downloaded episodes always stay, however old. After you pick a larger number, older episodes come back as each show refreshes.

## v1.20.1 (2026-12-21)

- The Podcasts list shows every show. It used to stop at the 50th.
- A long Podcasts list no longer reloads every 2 seconds while shows are loading, the likely cause of the Q2 freezing as you scrolled it.
