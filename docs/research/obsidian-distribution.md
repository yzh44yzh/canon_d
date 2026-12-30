# Canon D for Obsidian — repository and distribution

[Research question #22](https://github.com/yzh44yzh/canon_d/issues/22)

**Recommendation.** Use a separate public GitHub repository from the start.
This keeps the directory listing, build and releases specific to the plugin.
The [submission guide][submit] specifies root files and accessible source.
It does not explicitly require a dedicated repository or root-level TypeScript.

| Choice | Development | Publication consequences |
| --- | --- | --- |
| Keep sources in `canon_d/plugin/` | Run the TypeScript build there. Review changes alongside Go behavior and shared examples. | Put plugin metadata at the repository root. Expand the [existing README](../../README.md) to explain plugin use and verify the [license](../../LICENSE) covers it. Reserve bare numeric tags for the plugin. All apps share one release feed. |
| Separate repository | Run the build at its root. Keep a versioned set of test decks aligned with Canon D. | Give the plugin its own README, license, manifest, tags and release workflow. Cross-project behavior changes need coordination. |

The [submission form][setup] takes a repository URL. The directory reads the
root manifest on the default branch at HEAD [during submission][submit].
A manifest only under `plugin/` would therefore work for a local build copied
into a vault but would miss the directory lookup.

## Personal use in either layout

- **Suggested workflow.** Follow the [sample plugin][sample] with Node,
  `npm install`, `npm run dev` for watch mode and `npm run build` for releases.
  These scripts, the template and GitHub Actions are optional conveniences.
- **Install.** Copy `main.js`, `manifest.json` and any `styles.css` to
  `<vault>/.obsidian/plugins/<id>/` on each test device using the default
  configuration folder. Reload Obsidian, allow community plugins and enable
  the plugin. For manual upgrades replace those assets and reload, leaving
  saved data in place. No directory submission is needed. See the
  [manual installation example][sample] and [plugin controls][help].
- **Desktop and mobile.** Match the folder and manifest ID, set
  `isDesktopOnly: false`, avoid Node and Electron runtime dependencies and
  test the same bundle on both platforms. Choose a unique lowercase ID
  using letters and hyphens, excluding `obsidian` and a trailing `plugin`.
  See the [manifest reference][manifest].

## Community Plugins in either layout

1. Make source available for review on GitHub. Include `README.md`, `LICENSE`
   and `manifest.json` at the root. Check [submission requirements][rules]
   and set `minAppVersion` to the oldest compatible app version.
2. [Publish a GitHub release][submit] tagged exactly like the manifest
   version, e.g. `1.0.0`. Prefixes such as `v` or `plugin-` break lookup.
   Attach individual `main.js`, `manifest.json` and optional `styles.css`
   files. The release title is free-form.
3. [Sign in and connect GitHub][setup] at [Obsidian Community](https://community.obsidian.md).
   Choose **Plugins → New plugin**, supply the repository URL and owner,
   resolve review errors with incremented releases and select **Publish**.
   Follow the [current submission guide][submit] here. The [sample README][sample]
   still describes an older pull request process.
4. For updates repeat the version and release steps without resubmitting.
   Keep root `versions.json` mapping plugin versions to minimum app versions
   so older clients can find compatible releases. This is a
   [compatibility fallback][lookup], separate from the release attachments.
   Users [check for updates and apply them][help] in Community plugins.

[submit]: https://docs.obsidian.md/plugins/releasing/submit-plugin
[setup]: https://docs.obsidian.md/community-directory/set-up-and-claim
[rules]: https://docs.obsidian.md/community-directory/submission-requirements-for-plugins
[manifest]: https://docs.obsidian.md/manifest
[sample]: https://github.com/obsidianmd/obsidian-sample-plugin#readme
[lookup]: https://github.com/obsidianmd/obsidian-releases#how-community-plugins-are-pulled
[help]: https://obsidian.md/help/community-plugins
