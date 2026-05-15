# Changelog

## [1.0.0] - 2026-05-15

### Added
- Initial release of Screen Flash Alert plugin.
- Full-screen flash overlay triggered by desktop notifications (DMs and @mentions).
- Configurable flash color, count, and duration via System Console.
- Focus-aware mode: optionally suppress flashing when Mattermost is the active window.
- `/screenflash test` slash command to trigger a test flash on demand.
- `/screenflash status` slash command to display current configuration.
- Built on the MattermostFederal plugin template with full build tooling, Docker dev environment, SBOM generation, and vulnerability scanning.
