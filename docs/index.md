# laravel-go-semver

Go port of [`composer/semver`](https://github.com/composer/semver): version normalization, constraint parsing, comparison, sorting, and interval analysis.

The module splits into a dependency-free core (`semver`) that imports only the Go standard library and a Laravel for Go adapter (`laravelsemver`) with application configuration, context helpers, and validation rules.

| If you want to… | Read |
| --- | --- |
| Install the module and normalize, match, and sort your first versions | [Getting started](getting-started.md) |
| Understand constraint syntax, bounds, intervals, compaction, and compiled matching | [Constraints and intervals](constraints-and-intervals.md) |
| Register the Laravel for Go package and validate versions or constraints in forms | [Laravel integration](laravel.md) |
| Follow end-to-end recipes for release APIs, upgrade checks, and error handling | [Cookbook](cookbook.md) |
| Map PHP `composer/semver` classes, methods, and exceptions to Go | [Migrating from PHP](migrating-from-php.md) |
| Diagnose invalid version or constraint errors, dev-branch matching, and stability rejections | [Troubleshooting](troubleshooting.md) |

See [SECURITY.md](../SECURITY.md) for reporting vulnerabilities.

Community package, not affiliated with Laravel.
