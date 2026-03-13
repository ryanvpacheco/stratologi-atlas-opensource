# Data Contributions

This folder contains community-contributed geographic data organized by country (ISO 3166-1 alpha-2 code).

## Available countries

| Folder | Country | Status |
|--------|---------|--------|
| [BR](./BR/) | Brazil | ✅ Core data complete |

## Want to add your country?

1. Create a folder with the ISO2 code (e.g. `PT/` for Portugal)
2. Add a `README.md` describing the data and sources
3. Add a `data.json` following the schema below
4. Open a Pull Request with title `[XX] Add <country> data`

## Folder structure

```
contributions/
└── XX/               ← ISO2 country code (uppercase)
    ├── README.md     ← data description and sources
    └── data.json     ← the actual data
```

## Base schema for data.json

```json
{
  "country": "XX",
  "cities": [],
  "neighborhoods": [],
  "streets": [],
  "postal_codes": []
}
```

See each country's `README.md` for the complete field reference.

## Guidelines

- Data must come from **official or open sources** (IBGE, OSM, government portals)
- Always mention the **source** in your PR
- Names in the **local language** of the country
- No personal data, no credentials
