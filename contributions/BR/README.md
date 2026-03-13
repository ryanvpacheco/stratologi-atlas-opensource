# Brazil (BR) — Data Contributions

## What's included

| Data | Source | Status |
|------|--------|--------|
| States (27) | IBGE | ✅ Complete |
| Cities (5,571 municipalities) | IBGE / GeoNames | ✅ Complete |
| Neighborhoods | OpenStreetMap | 🔄 In progress |
| Streets | OpenStreetMap | 🔄 In progress |
| Postal codes (CEP) | OpenStreetMap | 🔄 In progress |

## How to contribute Brazilian data

### Fixing a city name or coordinate

Edit `data.json` and open a PR with the title `[BR] Fix city name: <city>`.

Always include the source (e.g. IBGE portal, official government site).

### Adding missing neighborhoods or streets

If you have local knowledge of a city's neighborhoods or streets that are missing or incorrect, add them to `data.json` under the appropriate section.

### Data schema

```json
{
  "cities": [
    {
      "name": "São Paulo",
      "state_code": "SP",
      "population": 12325232,
      "latitude": -23.5505,
      "longitude": -46.6333
    }
  ],
  "neighborhoods": [
    {
      "name": "Vila Madalena",
      "city": "São Paulo",
      "state_code": "SP"
    }
  ]
}
```

## Official data sources for Brazil

- **IBGE**: https://www.ibge.gov.br
- **OpenStreetMap Brazil**: https://www.openstreetmap.org
- **Correios (CEP)**: https://www.correios.com.br
