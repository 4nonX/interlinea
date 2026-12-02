# What stays compatible

From version 1.0 on, Interlinea's versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html): a release
that breaks one of the promises below is a new major version (2.0), and
says so in its notes. A minor version (1.1, 1.2) adds; a patch version
(1.0.1) fixes. Versions before 1.0 made no such promise.

## Your data

- **A newer version opens what an older one saved.** The data folder of
  the desktop app and of a team server (accounts, projects, memories and
  termbases), whether in SQLite or PostgreSQL, is brought up to date by
  any later version when it starts, in place. Every release keeps a data
  folder with one of everything in it, and a test opens each with the
  current code and works on it ([running.md](running.md#upgrades)); the
  oldest kept is 0.1.0.
- **Going back needs the backup.** A store saved by a newer version is
  not opened by an older one, which says so and doesn't start: back up
  before upgrading, and restore that backup to go back.
- **What goes out stays readable.** TMX, TBX, MultiTerm XML, CSV and
  Excel exports, bilingual files and return packages are written to the
  formats' own rules and the expectations of the tools that read them,
  not to Interlinea's: they don't change with Interlinea's versions. A
  backup made with `interlinea-server backup` is a data folder, and the
  first rule holds for it.

## For programs

- **The API** (`/api`, described in [api.md](api.md) and at
  `/api/openapi.json`): within 1.x a route, a field of a request or an
  answer, and an error code are not removed or renamed, and a field does
  not change its meaning or type. New routes and new fields in answers
  may come in any minor version, so a client ignores fields it does not
  know. A field a request does not need now is not made required.
- **The MCP endpoint** (`/mcp`, [integration.md](integration.md)): its
  tools keep their names and the arguments they take; new tools and new
  optional arguments may come.
- **The command line** (`interlinea`, [cli.md](cli.md)): commands and
  options keep their names and meaning, and exit codes stay as they are.
  What a command prints for people to read may change; what it prints as
  JSON or into files follows the API's rule.
- **The live feed** (`/api/events`): an event keeps its type and its
  fields; new types may come, and a client ignores types it does not
  know.

## Apps and servers together

The desktop app and the browser client of a version are made for a team
server of the same version. Within 1.x a server keeps answering what the
apps of earlier 1.x versions ask, so a team can upgrade the server before
everyone has upgraded their app. An app newer than its server may offer
something the server cannot do yet, and then says what the server
answered; upgrade the server to the app's version.

## What may change at any time

The look and wording of the apps, keyboard shortcuts that are not the
standard ones of the system, the layout of the data folder's files (open
them only through Interlinea or its API), the settings kept on a
computer, and anything marked as preview in the documentation.
