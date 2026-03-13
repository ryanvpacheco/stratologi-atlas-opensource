# Contributing to Stratologi Atlas

Thank you for your interest in contributing! This project is community-driven — every contribution makes the data better for everyone.

## Ways to Contribute

- **Data corrections** — fix wrong names, coordinates, or missing records
- **New country data** — add neighborhoods, streets, or postal codes for your country
- **Bug reports** — report API errors or data inconsistencies
- **Feature requests** — suggest new endpoints or data fields
- **Code improvements** — performance, refactoring, new importers

---

## Contributing Data (No code required)

Each country has its own folder under `contributions/`:

```
contributions/
├── BR/         ← Brazil
│   ├── README.md
│   └── data.json
├── PT/         ← Portugal
│   ├── README.md
│   └── data.json
└── ...
```

### Adding or updating a country

1. Fork the repository
2. Navigate to `contributions/<ISO2>/`
3. Edit `data.json` following the schema in that folder's `README.md`
4. Open a Pull Request with:
   - The ISO2 country code in the PR title (e.g. `[PT] Add neighborhoods for Lisbon`)
   - Source of the data (IBGE, OSM, official government data, etc.)
   - Brief description of what changed

### Data quality rules

- Names must be in the **local language** of the country
- Coordinates in **decimal degrees** (WGS84)
- No duplicate entries
- All required fields must be filled

---

## Contributing Code

1. Fork and clone the repository
2. Create a branch: `git checkout -b feat/your-feature`
3. Make your changes following the existing code patterns
4. Run `make vet` and `make test` — both must pass
5. Open a Pull Request with a clear description

### Code standards

- Go 1.23+
- Follow existing naming conventions (English routes, Portuguese DB columns)
- All handlers must have Swagger annotations
- No hardcoded credentials — use environment variables

---

## Pull Request Checklist

Before submitting, make sure:

- [ ] The PR title is clear and follows the pattern `[TYPE] Description`
  - Types: `[BR]`, `[US]`, `[PT]`, `feat`, `fix`, `docs`, `refactor`
- [ ] No `.env` files or credentials are included
- [ ] `make vet` passes
- [ ] Data sources are mentioned in the PR description

---

## Reporting Issues

Use the GitHub Issues templates:
- **Bug report** — something is broken
- **Data error** — wrong or missing geographic data
- **Feature request** — new functionality

---

## Code of Conduct

Be respectful. We welcome contributors from all backgrounds.
See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
