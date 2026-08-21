
# SimpleForge Features


## Core Platform

* Self-hosted game backend
* Written in Go
* PostgreSQL persistence
* Docker-based deployment

## Multi-Tenancy

* Support for multiple games/projects
* Tenant isolation
* Tenant administration through the CLI

## API Key Authentication

* Create and manage API keys
* Associate API keys with tenants
* Authenticate game clients and backend services

## Player Management

* Create and identify players
* Store player-related game data
* Soft-delete players without immediately destroying underlying data

## Player Stats

* Store arbitrary player statistics
* Use player stats directly in leaderboard calculations

## Events

* Record gameplay events
* Use event data as part of scoring and statistical systems

## Leaderboards

* `SUM`
* `AVG`
* `MIN`
* `MAX`
* Formula-based leaderboards
* Leaderboard filters
* Percentile calculations
* Highest-score-wins rankings
* Lowest-score-wins rankings

## CLI Administration

* Tenant management
* API key management
* Administrative setup without manually modifying the database

## Soft Deletion

* Logically delete records while preserving underlying data

## Testing

* 504+ unit tests
* 105+ integration tests

## Deployment Philosophy

* Lightweight
* Self-hostable
* Designed for indie and game developers
* Provides common backend functionality without requiring a large proprietary Backend-as-a-Service platform

## Standout Feature

SimpleForge's leaderboard engine goes beyond basic score storage and sorting. It supports aggregation, formulas, filters, percentiles, and inverse rankings, allowing developers to build significantly more expressive competitive and statistical systems.

## Start SimpleForge

simpleforge serve

## TODO

* Add Documentation\
* Add Marketing Site\
* Add Finish Unity SDK\
* Publish\
* Market
