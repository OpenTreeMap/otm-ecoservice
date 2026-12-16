# ecoservice

REST services for calculating eco benefits for trees in an [OpenTreeMap](https://github.com/OpenTreeMap) database.

## Getting Started

This project now builds with modern Go modules and a current Go toolchain. The intended build baseline is Go 1.26.x, tested with Go 1.26.5. The only native dependency is GEOS via CGO.

On Ubuntu 26.04, install the build dependencies with:

```bash
sudo apt update
sudo apt install -y build-essential pkg-config libgeos-dev
```

Install Go 1.26.5 separately rather than relying on the distro Go package if you want the same toolchain used by this repository metadata. For example:

```bash
wget https://go.dev/dl/go1.26.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.26.5.linux-amd64.tar.gz
export PATH=/usr/local/go/bin:$PATH
go version
```

The build expects these Linux prerequisites to be present:

- A C toolchain from `build-essential` for CGO
- `pkg-config` so CGO can discover GEOS headers and libraries
- `libgeos-dev` for the GEOS C API used by the service

The module metadata pins `go 1.26.0` with `toolchain go1.26.5`, and `make test` or `make build` will refuse older Go versions.

If you need a local PostgreSQL 18 instance with PostGIS support:

```bash
sudo apt install -y postgresql-18 postgresql-client-18 postgresql-18-postgis-3
sudo -u postgres psql -c "CREATE ROLE otm LOGIN PASSWORD 'otm';"
sudo -u postgres psql -c "CREATE DATABASE otm OWNER otm;"
sudo -u postgres psql -d otm -c "CREATE EXTENSION IF NOT EXISTS postgis;"
```

Run the test suite and build the service from the repository root:

```bash
make test
make build
```

The compiled binary is written to `build/ecobenefits`.

If you want a release archive, use the `release` target:

```bash
make release
```

## Running the ``ecoservice``

The ``ecobenefits`` executable must be run with certain environment variables set:

```
OTM_DB_USER = 'otm'
OTM_DB_PASSWORD = 'otm'
OTM_DB_NAME = 'otm'
OTM_DB_HOST = 'localhost'
OTM_DB_PORT = '5432'
OTM_DB_SSLMODE = 'disable'
OTM_ECO_DATA_DIR = Absolute or relative path to the data directory
OTM_ECO_PORT = '13000'
```

Once environment variables have been set, the ``ecobenefits`` service can be launched with:

```bash
./build/ecobenefits
```

`OTM_DB_SSLMODE=disable` is the default for local PostgreSQL development. Set it to `require`, `verify-ca`, or `verify-full` when connecting to a managed PostgreSQL 18 service that enforces TLS.

## Example Calculation

20 inch Common Fig

Identify the OTM2/USDA code for the given species:
FICA

Determine the region the tree is in. For our example
we'll use Inland Empire (InlEmpCLM).

Determine the itree code using the master species list
and the selected region.
BDS OTHER

Calculations then are determined by linear interpolation
from the root resource sheets.

For the electricity case we use this csv:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__electricity.csv

The diameter ranges are in centimeters so we convert 20 in into 50.8
cm. Using those data we find the following range:

```
            38.10   53.34
BDS OTHER  189.2   189.2
```

In this case we're interpolating over a horizontal line so we get 189.2 kwh.

Doing the same for natural gas:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__natural_gas.csv

```
            38.10   53.34
BDS OTHER  -81.4   -81.4
```

So the natural gas savings is computed to be -81.4 kbtus. That ends up
as -0.814 therms or -23.86 kwh

Continuing with stormwater:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__hydro_interception.csv

```
            38.10   53.34
BDS OTHER    3.16    3.16
```

So we get 3.16 m^3 of water, which converts to 842 gal

Carbon calculations can be performed in the same manner. For storage:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__co2_storage.csv

```
            38.10   53.34
BDS OTHER  569.6   569.6
```

569.6 kgs of CO2 stored converts to 1315 lbs.

CO2 avoided:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__co2_avoided.csv

```
            38.10   53.34
BDS OTHER   55.7    55.7
```

55.7 kgs of CO2 avoided converts to 122.8 lbs

CO2 sequestered:
https://github.com/OpenTreeMap/otm-ecoservice/blob/master/data/output__InlEmpCLM__co2_sequestered.csv

```
            38.10   53.34
BDS OTHER   24.6     0.0
```

Here we have to actually calculate:

```
m = dx/dy = -24.6 / 15.24 = -1.614
y0 = y - mx = 0.0 - 53.34 * -1.614 = 86.1
y = mx + b = -1.614 * 50.8 + 86.1 = 4.1 kgs = 9.06 lbs
```

We can test this particular case by running an eco benefits server and
using the curl utility:

```
$ curl "localhost:13000/eco.json?otmcode=FICA&diameter=20&region=InlEmpCLM"

{
  "Benefits": {
    "aq_nox_avoided": 0.1102,
    "aq_nox_dep": 0.119,
    "aq_ozone_dep": 0.35,
    "aq_pm10_avoided": 0.0273,
    "aq_pm10_dep": 0.185,
    "aq_sox_avoided": 0.2183,
    "aq_sox_dep": 0.016,
    "aq_voc_avoided": 0.0273,
    "bvoc": 0,
    "co2_avoided": 55.7,
    "co2_sequestered": 4.1000000000000085,
    "co2_storage": 569.6,
    "electricity": 189.2,
    "hydro_interception": 3.16,
    "natural_gas": -81.4
  }
}
```

### Terminology

#### Factors
What i-Tree calls 'benefit categories', we refer to as 'factors' in our source. These are distinct ways in which environmental influence can be quantified for trees. Examples include 'CO2 avoided' and 'electricity (saved)'.
