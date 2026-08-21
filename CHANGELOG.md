# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0-beta] - 2025-08-21

## Added
- built-in shell interpreter

## [0.4.0-alpha] - 2026-08-21

## Added
- `export` command
- `import` command

## [0.3.0-alpha] - 2026-08-15

### Added
- `search` command
- `-v` and `--version` flags for root command

### Changed
- Switched from raw sql to sql builder for easier dynamic query construction and easier maintenance 

### Fixed
- Now `--name` parameter for `add` command is required

## [0.2.1-alpha] - 2026-08-14

### Fixed
- Prevented creating spells with reserved names
- Improved error messages

## [0.2.0-alpha] - 2026-08-08

### Added
- Configuration options

## [0.1.0-alpha] - 2026-08-04

### Added
- Core CLI
- `add` command
- `rm` command
- Spell parameters