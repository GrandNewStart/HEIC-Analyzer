# HEIC Analyzer

This Go script analyzes a given HEIC file and returns a json file of it.

## How to run
```bash
go run . "{ARG_1}" "{ARG_2}" {ARG_3}
```
- `ARG_1`: path of your HEIC file (necessary)
- `ARG_2`: path of your result json file (optional, default to `result.json`)
- `ARG_3`: boolean value (optional, default to `false`)
  - `true`: include raw data in the result
  - `false`: exclude raw data in the result


## Result Example
```json
[
  {
    "type": "ftyp",
    "size": 44
  },
  {
    "type": "meta",
    "size": 32072,
    "children": [
      {
        "type": "hdlr",
        "size": 33
      },
      ...
      {
        "type": "iref",
        "size": 230
      },
      {
        "type": "iprp",
        "size": 29133,
        "children": [
          {
            "type": "ipco",
            "size": 28731,
            "children": [
              {
                "type": "colr",
                "size": 548
              },
              ...
              {
                "type": "mdat",
                "size": 1099829
              }
            ]
          }
        ]
      }
    ]
  },
  {
    "type": "mdat",
    "size": 1099829
  }
]
```