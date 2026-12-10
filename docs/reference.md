# Far Horizons — Engine Implementation Reference

Mechanical specification of the game as the engine implements it. The engine is in `engine/`, copied from the Go port in `playbymail/fh` at commit `062fa0c`, which follows the C engine at `playbymail/Far-Horizons` tag `v7.5.17`. Its behaviour suite (`engine/behaviour`) is the gate for these rules. Where the player manual (`manual.md`) describes a rule the engine does not carry out, the rule is listed in [Appendix A](#appendix-a-manual-rules-the-engine-does-not-implement) instead of the main text. All arithmetic truncates (drops fractions) unless explicitly marked **round up** or **round half up**.

---

## 1. Turn Structure & Order Syntax

### 1.1 Turn Execution Pipeline
1. **Locations** (no orders) — Recomputes every planet's economic efficiency (§4.2) and rebuilds the **locations index**: for each species, every sector that holds one of its populated colonies or one of its ships (ships forced to jump or that jumped during combat are left out). Combat uses the index to find the sectors where species meet; Finish uses it to update contacts; reports use it to list aliens in each sector. Production uses the efficiency computed here.
2. **Combat** (`START COMBAT`) — Full combat, bombardment, germ warfare, siege.
3. **Pre-Departure** (`START PRE-DEPARTURE`) — Transfers, naming, landing/orbiting/deep, installs, unloads, disbands, base builds, repairs, scans, messages, diplomacy, economic transfers, destroys.
4. **Jumps** (`START JUMPS`) — `JUMP`, `PJUMP`, `WORMHOLE`, `MOVE`, `VISITED`.
5. **Production** (`START PRODUCTION`) — Per-planet `PRODUCTION PL <name>` blocks: `BUILD`, `CONTINUE`, `IBUILD`, `ICONTINUE`, `UPGRADE`, `RECYCLE`, `RESEARCH`, `DEVELOP`, `SHIPYARD`, `HIDE`, `AMBUSH`, `INTERCEPT`, `ESTIMATE`, diplomacy. Species are processed one at a time; each species' interceptions execute right after its own production orders, against ships that jumped in this turn. After a species' orders, every planet it gave no `PRODUCTION` order still produces automatically (disbanded colonies and planets with zero base are skipped).
6. **Post-Arrival** (`START POST-ARRIVAL`) — Transfers (to any planet, populated or not), naming, landing/orbiting/deep (no `ORBIT` for ships that `MOVE`d this turn), repairs, scans, telescopes, terraforming, messages, diplomacy, economic transfers, `TEACH`, `DESTROY`, `AUTO`.
7. **Locations** (again, no orders) — The same recomputation as step 1, so strike combat sees where ships are after the Jumps phase and Post-Arrival movement.
8. **Strikes** (`START STRIKES`) — Limited combat (options 0–4 only; no bombardment, germ warfare, or siege). Ambushes prepared in Production fire here before normal combat. No game time elapses between Strikes of turn $T$ and Combat of turn $T+1$.
9. **Finish** — End-of-turn housekeeping, in this order:
   1. The turn number goes up by 1.
   2. Any mining-difficulty increase stored with a planet is applied and cleared. The engine never stores one itself; mining colonies raise their planet's difficulty during production (§4.5).
   3. For each species (skipped when the new turn is 1):
      1. Mishap log.
      2. Disbanded-colony salvage (§4.8).
      3. EUs received from other species, sieges and looting are credited.
      4. Jump-portal and telescope detection notices.
      5. Tech levels rise from research spending, plus private-sector increases (§8.1); newly available high-tech items are listed.
      6. Knowledge received by `TEACH` is applied (§8.2).
      7. Each colony: pending units are installed, hiding expires, assimilation (§7.5), population growth (§4.6), attrition, and homeworld base growth (§4.1).
      8. Ship and starbase aging: `+1`, capped at `49`. Ships under construction do not age.
      9. Landing-request, construction and siege-detection logs.
   4. Messages are delivered.
   5. Economic efficiency is recomputed for every planet (§4.2) and the locations index is rebuilt, as in step 1.
   6. Each species' contacts and fleet maintenance cost (§4.2) are updated.

   Status reports are rendered separately after the turn ends.

### 1.2 Order File Syntax & Parsing
- Sections are delimited by `START <section>` and `END` (or `END <section>`). Sections may appear in any order in the file but **always execute in pipeline order** (§1.1).
  - The parser reads a section from its first `START` line up to `END` or end of file. A second `START` for the same section is ignored.
  - A `START` line inside an open section is rejected as an invalid command, not treated as a new section. So a missing `END` pulls the following sections' orders into the open section, and the ones that section also accepts run there.
- Comments start with `;` and run to end of line. Blank lines are ignored. Leading spaces, tabs and commas are ignored. A leading mail header (from a `From ` line to the first blank line) is skipped. Lines longer than 1023 bytes are split, and the rest is read as a new line.
- Command words are case-insensitive and matched by their **first 3 characters** only; remaining characters are ignored.
- Class abbreviations are mandatory on all entity/item references. The parser upper-cases only the first two letters; the sub-light `S` suffix is recognized in either case. `MI` and `MA` are accepted for `IU` and `AU` in `TRANSFER`, `INSTALL` and `BUILD`.
- **Name delimiters:** Names may contain spaces and any printable ASCII characters except `,`, `;`, and tabs. Max length: **31 characters** (truncate longer). The engine does not forbid a leading digit, but a name that starts with a digit may be read as a number where the abbreviation is left out.
  - A name not at end-of-line must be terminated by `,` or tab. Trailing spaces before `;` or EOL are stripped.
  - When a lookup fails, the engine rewrites spaces into commas by heuristic and reads the line again. This applies to `BASE`, `DEEP`, `LAND`, `ORBIT`, `REPAIR`, `TRANSFER`, the jump orders and `IBUILD`.
  - Case is preserved from first definition for reports.
  - **Lookups are fuzzy.** A case-insensitive exact match wins. Otherwise the closest name of 5 or more characters is used if it is close enough, so small misspellings match. A few orders require exact spelling, such as the ship in `RECYCLE` and `DESTROY`.
  - Ship, transport, and starbase names must be **unique per species across all classes** (e.g., `CT Foo` and `FF Foo` conflict).
  - Species, government, government-type and homeworld names must be **5 to 31 characters** at setup; a longer name is rejected, not truncated. Avoid `$`, `!`, `"`. `ATTACK` and `HIJACK` by name also need at least 5 characters.
- **Zero-quantity rule (`0`):**
  - Where applicable, `0` means "all available / as much as needed".
  - In production commands (`BUILD`, `CONTINUE`, `UPGRADE`, `DEVELOP 0 ...`), an explicit `0` spends **only** planet production/RMs and **does not** draw Economic Units (EUs) from the treasury. Omitting the limit (e.g., `DEVELOP PL <name>`, `BUILD <ship>`, `CONTINUE <ship>`, `UPGRADE <ship>`) **does** draw EUs if needed.
  - In `ATTACK 0` / `HIJACK 0`, `0` targets all declared `ENEMY` species at that battle location.
  - In `ENEMY <n>` / `NEUTRAL <n>`, any numeric argument applies to **all** species (including unmet) and also cancels every alliance.
- **Order context:** Combat and Strikes orders need a preceding `BATTLE` ("Missing BATTLE command!"). Production orders other than `ALLY`, `ENEMY` and `NEUTRAL` need a preceding `PRODUCTION` order.

---

## 2. Galaxy, Stars & Planets

### 2.1 Coordinates & Distance
- 3D Cartesian integer coordinates `(X, Y, Z)` with `X, Y, Z >= 0` (in parsecs).
- Euclidean distance: `d = sqrt((X2 - X1)^2 + (Y2 - Y1)^2 + (Z2 - Z1)^2)`.
- A `(X, Y, Z)` triple is a **sector**. Most sectors are empty; star systems have 1–9 planets numbered `1..N` innermost to outermost.

### 2.2 Star Spectral Class
- Format: `[type][color][size]`
  - Type: ` ` (main sequence), `d` (dwarf), `g` (giant), `D` (degenerate dwarf).
  - Color: `O`, `B`, `A`, `F`, `G`, `K`, `M`.
  - Size: `0` (hottest) through `9` (coolest).

### 2.3 Planet Properties
- **Planet Number (`p`):** `1..N` (orbit order).
- **Diameter:** integer, in thousands of km.
- **Gravity:** decimal, in Earth gravities (e.g., `1.00`). Used for Resort Colony eligibility (`<= homeworld gravity`); not used in LSN.
- **Temperature Class (`TC`):** integer `1..30` (`1 = -273°C`, `2 = -240°C`, then `+30°C` per class up to `30 = 600°C`; Earth = `11`).
- **Pressure Class (`PC`):** integer `0..29` (`0 = 0 atm` vacuum; `1..29 = 2^(PC - 10)` atm; Earth = `10`).
- **Mining Difficulty (`MD`):** positive decimal; higher = harder to mine.
- **Atmosphere:** up to 4 gases summing to 100% (empty if `PC = 0`).
  - Gas symbols (13): `H2`, `CH4`, `He`, `NH3`, `N2`, `CO2`, `O2`, `HCl`, `Cl2`, `F2`, `H2O`, `SO2`, `H2S`.

### 2.4 Life Support Needed (`LSN`)
Computed per `(species, planet)`:
- `+3` if the species' required gas is absent or outside the species' required `[min%, max%]` range.
- `+3` for **each** gas in the planet's atmosphere that is poisonous to the species.
- `+3 * |planet.TC - homeworld.TC|`.
- `+3 * |planet.PC - homeworld.PC|`.
- Colonization requires `species.LS >= LSN`. Otherwise the colony attempt fails / colony is destroyed.

---

## 3. Species Setup & Diplomacy

### 3.1 Starting Tech Levels
- Six tech levels (no hard upper cap): `MI` (Mining), `MA` (Manufacturing), `ML` (Military), `GV` (Gravitics), `LS` (Life Support), `BI` (Biology).
- `MI = 10`, `MA = 10` fixed at start.
- `ML + GV + LS + BI <= 15`. Setup rejects only a sum above 15; a lower sum is accepted. In the `.cfg` text config an explicit value must be `1..15`; a level is `0` only when its key is left out or given no value.
- **Zero-tech rules:**
  - If a tech level is `0`, it receives no private-sector increases and `RESEARCH` on it is refused until `TEACH` from another species gives knowledge above `0` (§8.1).
  - If `GV == 0`: species may only build sub-light ships (an FTL ship needs `GV >= 1`).
  - If `ML == 0`: the species' ships fire no shots in combat.
  - `LS == 0` gives no special combat rule; ships keep their base shields (§7.2). Any formula that divides by `LS` (the production penalty, §4.2, and colony growth, §4.6) fails with a division by zero, so an `LS`-0 species crashes the turn as soon as it has a colony ([sidereal#3](https://github.com/mdhender/sidereal/issues/3), [fh#112](https://github.com/playbymail/fh/issues/112), [Far-Horizons#29](https://github.com/playbymail/Far-Horizons/issues/29)). Species set up for real games have `LS >= 1`.
- Homeworld starts with `shipyard_capacity = 1`, `LSN = 0`, no ships, no planetary defenses.

### 3.2 Diplomatic Relations
- Per directed pair `(species A -> species B)`: `NEUTRAL` (default), `ALLY`, or `ENEMY`.
- Persists across turns until changed.
- `ENEMY <n>` / `NEUTRAL <n>` (any integer): sets status for all species, including unmet species (for `ENEMY`, newly met species start as `ENEMY` instead of `NEUTRAL`). Either form also cancels every alliance the species has declared.
- `ALLY` requires a specific already-met species (no numeric wildcard).
- **Effects of `ALLY`:**
  - Allows ally ships to `LAND` on your populated planets (by planet number).
  - Allows ally ships to use your Jump Portals (`PJUMP`).
  - If an ally is attacked at a battle location where you are present, you automatically fight on the ally's side.
  - Being attacked by a declared `ALLY` grants the attacker 1 **Surprise** round (unless you issued `BATTLE` at that sector; see §7.2) and triggers **Betrayal**: after the combat/strike phase your status toward the attacker becomes `ENEMY`. Every other species that is allied with and in contact with both the attacker and you also declares the attacker `ENEMY`. The attacker's own statuses do not change.
  - A field-distorted attacker never surprises and never triggers betrayal.
- **Effects of `ENEMY`:**
  - Targeted by `ATTACK 0`, `HIJACK 0`, and `INTERCEPT`.
  - Blocks `SEND`, `TEACH`, `IBUILD`, and `ICONTINUE` to that species.
- `SEND`, `TEACH`, `ALLY` and `ESTIMATE` also require that the species has been met. `MESSAGE` does not.

---

## 4. Economy, Production & Colonies

### 4.1 Raw Materials & Production Capacity
- **Raw Material Units (`RM`) produced per turn:**
  `RM_produced = floor((MI * MiningBase) / MD)`
  - Unused `RM` carries over between turns. Newly produced `RM` is available in the same turn.
- **Production Capacity (`PCap`) per turn:**
  `PCap = floor(MA * ManufacturingBase)`
  - Unused `PCap` does **not** carry over.
- **Equal-spending rule:** Every 1 unit of production cost consumes `1 RM` + `1 PCap` (so max normal spend is `min(available_RM, PCap)`).
- **Homeworld growth:** Each turn the homeworld's combined base grows by `floor(2% * (MiningBase + ManufacturingBase))`, in tenths. The increase is split between the two bases to balance mining against manufacturing, so one base may receive all of it. Growth runs whenever the planet is a homeworld, even while it recovers from bombing.

### 4.2 Modifiers Order (Colonies & Planets)
Applied in this exact sequence:
0. **Riot roll** (before anything else on each planet): if last turn's `FMC%` (step 3) is over 100%, let `j = FMC% - 100`. With probability `j%`, riots cut the planet's bases before this turn's output is computed: mining base by a random `1..j` percent (normal and mining colonies) and manufacturing base by a separate random `1..j` percent (normal and resort colonies).
1. **Production Penalty** (applies to all planets, including mining/resort colonies; a homeworld has `LSN > 0` only if another species terraforms the shared planet, because a species cannot terraform its own homeworld):
   `Penalty% = (100 * LSN) / LS`
   - Reduces both `RM` production and `PCap` by `Penalty%`.
   - If `LS == LSN`, penalty is 100% (0 output).
2. **Economic Efficiency (`EE`)**:
   - Let `TotalBase = sum(MiningBase + ManufacturingBase)` across **all species' colonies on the same planet**. Homeworlds are left out of the sum.
   - If `TotalBase <= 200.0`: `EE = 100%`.
   - If `TotalBase > 200.0`:
     `EE% = floor(100 * (200.0 + (TotalBase - 200.0) / 20) / TotalBase)` (i.e., base above 200.0 has 5% normal effect).
   - Every producer on the planet, **homeworld included**, multiplies its post-penalty production by `EE%`, **rounding half up**. A homeworld sharing its planet with alien colonies whose bases total more than 200.0 loses output.
   - `EE%` is recomputed by the Locations run at the start of the turn (§1.1 step 1), again before Strikes, and in Finish. Production uses the start-of-turn value, so bases lost in this turn's combat do not change it until the next run.
3. **Fleet Maintenance Cost (FMC):**
   - Base FMC per ship/starbase (including ships under construction):
     - Warship: `tonnage / 500`
     - Starbase: `tonnage / 1000`
     - Transport: `tonnage / 2500`
     - Sub-light discount: `-floor(25% * cost)` on each ship's base cost.
   - Species military discount: `discount% = floor(ML / 2)`.
   - `TotalFMC = BaseFMC - floor(BaseFMC * discount% / 100)` (the discount truncates, so the cost rounds up).
   - `FMC% = TotalFMC / TotalSpeciesProduction`, kept in hundredths of a percent and truncated. `TotalSpeciesProduction` is the sum over the species' named planets of each planet's post-penalty, EE-adjusted `min(RM + carried RM, PCap)`, with mining and resort colonies counted at `2/3` of their RM or PCap. It is computed in the previous turn's Finish phase.
   - Each planet's spendable production is reduced by `min(FMC%, 100%)`, **rounding half up**. Nothing is ever charged to the EU treasury; an `FMC%` over 100% only feeds the riot roll (step 0).
4. **Siege Reduction** (if planet is under siege):
   - Planet's spendable production reduced by `SiegeEffectiveness%` (max 95%). 25% of the lost production is converted to EUs and transferred to besieger(s) proportional to relative effectiveness.

### 4.3 Economic Units (EUs)
- Species-wide treasury; no ships or transfers needed between own planets.
- **Generation:** Automatically created at end of a planet's production from any unused `min(RM, PCap)` at 1:1 (`1 RM + 1 PCap -> 1 EU`). Cannot be built via `BUILD`.
- **Spending:** Automatically drawn when a planet's orders exceed normal spendable production (except on explicit `0`-quantity orders).
  - **Colony spending cap:** A colony may spend at most `normal_production` in EUs (total max spend = `2 * normal_production`). EUs a colony gains from `RECYCLE` go to the treasury but do not raise this cap.
  - **Homeworld:** Its EU limit is the treasury as it stood when the homeworld's production started, plus whatever it recycles this turn. While recovering from bombing, the limit is `4 * normal_production` (total max spend = `5 * normal_production`), plus whatever it recycles.

### 4.4 Shipyard Capacity
- Homeworld starts with `1` shipyard; colonies start with `0`.
- Each `BUILD`, `CONTINUE`, `IBUILD`, or `ICONTINUE` for a **ship, transport, or starbase** consumes 1 shipyard slot on that planet for the turn. Excess orders are ignored. Other items do not use shipyards.
- `SHIPYARD` (Production): adds `+1` shipyard to the planet. Max 1 per planet per turn. Cost = `10 * MA`. Forbidden on mining or resort colonies. The new shipyard can be used from next turn; this turn's slot count is fixed when the planet's production starts.
- A species can start at most 100 new ships per turn.

### 4.5 Colony Types & Rules
- **Restrictions:** Cannot colonize own homeworld (unless bombed, and only up to its highest pre-bombing economic base) or another species' homeworld (unless its population was completely wiped out by bombardment or germ warfare).
- **Installation (`INSTALL` / `UNLOAD`):** Pre-Departure only (takes full turn).
  - `1 CU + 1 IU -> +0.1 MiningBase`
  - `1 CU + 1 AU -> +0.1 ManufacturingBase`
  - `UNLOAD <ship|base>` transfers all `CU`, `IU`, `AU` from the ship/base to its current planet (orbiting or landed) and installs as many `IU` then `AU` as possible (including units already on the planet).
- **Normal Colony:** `MiningBase > 0` and `ManufacturingBase > 0` (or base 0 with population).
- **Mining Colony:** `MiningBase > 0` and `ManufacturingBase == 0`.
  - Produces no available population.
  - All `RM` produced is auto-sold to EUs at `floor(2 * RM / 3)`, then reduced by the fleet maintenance cut: `EU -= round_half_up(min(FMC%, 100%) * EU)`.
  - `MD` (stored in hundredths) rises by `floor(RM / 150)` hundredths during production, where `RM` is measured after the LSN penalty and EE and before the `2/3` sale. Under 150 RM gives no increase. Only mining colonies raise `MD`.
  - EUs added to species treasury; spendable same turn on other planets only if the mining colony's `PRODUCTION` block appears earlier in the order file.
  - No production order is forbidden, but the colony has no balance and no EU allowance, so orders that cost money fail with "Insufficient funds". `HIDE` is paid straight from the treasury with no cap (§4.7). `RECYCLE` and diplomacy orders also work.
- **Resort Colony:** `ManufacturingBase > 0`, `MiningBase == 0`, `planet.Gravity <= homeworld.Gravity`, and `LSN <= 6`.
  - Produces no available population.
  - `PCap` auto-converted to EUs at `floor(2 * PCap / 3)`, with the same fleet maintenance cut as mining colonies.
  - EUs added to species treasury (same ordering rule as mining colonies).
  - Cannot build shipyards, cannot be hidden (`HIDE`), cannot run `DEVELOP` on itself. Like a mining colony it has no balance, so only free orders (`RECYCLE`, diplomacy) succeed.

### 4.6 Population, Growth & Attrition
- **Available Population:** Required 1:1 to `BUILD` `CU` or `PD` (not required for ships or other items). Unused available population does **not** carry over to the next turn.
- **Homeworld available population:** `1500` units per turn. While a bombed homeworld recovers, it gets `floor(1500 * current_base / highest_pre_bombing_base)`; recovery ends once its base is back to the old high.
- **Colony Population Growth (normal colonies only):**
  - If `LSN > LS`, the colony is destroyed: its bases, available population, `CU` and `PD` are set to 0.
  - Base rate: `pct = floor(10 * (100 - floor(100 * LSN / LS)) / 100)` percent, which is `10%` when `LSN == 0` and `0%` when `LS == LSN`.
  - Random variation: `pct += r1 - r2`, two independent draws of up to `floor(pct / 4)`.
  - **Biology bonus** (colonies only): `+floor(BI / 20)` percentage points.
  - `available_population = floor(pct * total / 100)`, where `total = 10 * (MiningBase + ManufacturingBase) + CU + PD` (bases counted in tenths).
  - No growth for a colony made only of `PD`s, or for a colony whose mining or resort status changes this turn.
- **Colony Attrition:** At end of turn, immediately after normal population growth, if `available_population + 10 * (MiningBase + ManufacturingBase) + CU + PD` is below `50` (and `> 0`), subtract `1` unit in priority order:
  1. `available_population -= 1` (unreported)
  2. `CU -= 1`
  3. `PD -= 1`
  4. `ManufacturingBase -= 0.1`
  5. `MiningBase -= 0.1`

### 4.7 Hidden Colonies (`HIDE` in Production)
- Valid on normal colonies and mining colonies (including colonies with population and 0 installed base, at cost 0). Forbidden on homeworlds, resort colonies, or besieged planets.
- Lasts 1 turn. Cost = `floor(MiningBase + ManufacturingBase)` at start of turn. A mining colony pays it straight from the treasury, with no spending cap.
- Hides the colony, landed ships, and ships under construction from aliens in the sector. Orbiting ships and starbases remain visible.
- **Revealed if:** another species has population (`CU`/`PD`/bases) on the same planet (transferred in Pre-Departure and remaining until next turn), or detected by a Gravitic Telescope.

### 4.8 Disbanding Colonies (`DISBAND PL <name>`)
- Pre-Departure only. Forbidden on homeworld or besieged planet. Also deletes a named uncolonized planet record.
- Immediate effects:
  1. Converts bases back to units: `10 * (MiningBase + ManufacturingBase)` `CU`, `floor(5 * MiningBase)` `IU` (50% efficiency), `floor(5 * ManufacturingBase)` `AU` (50% efficiency).
  2. Marks colony as `disbanded`; marks all landed ships (including under construction) and orbiting starbases as `salvage`. Any ship subsequently `LAND`ed or starbase `ORBIT`ed there is also marked `salvage`.
  3. `salvage` units cannot execute `MOVE`, `ORBIT`, `DEEP`, `JUMP`, `PJUMP`, or `WORMHOLE`, and take no part in combat, but **can** participate in `TRANSFER` and serve as Jump Portals (`PJUMP`) for other ships. Salvage status is worked out from the unit's location each time; it is not stored.
- Finish-phase cleanup (§1.1 step 9, before aging): everything remaining on the disbanded planet, all `salvage` ships/starbases, and their cargo are converted to EUs at **50% of their normal `RECYCLE` value** and added to treasury. Ships are valued at their age before this turn's aging. All planet name/colony records for this species are deleted. `IU`/`AU` queued for installation that turn are lost, not salvaged.

---

## 5. Ships, Starbases, Items & Construction

### 5.1 Ship & Transport Specifications
- **Max Tonnage** (ships, transports, starbases): `5000 * MA`.
- **Warship Carrying Capacity:** `tonnage / 10,000`.
- **FTL Cost:** `tonnage / 100`.
- **Sub-Light Cost:** `75%` of FTL cost (`-25%`). Class abbreviation gets suffix `S` (e.g., `FFS`, `TR10S`).
- **Multi-turn construction:** Only ships and transports may be built over multiple turns (`BUILD` + `CONTINUE`). All other items must be built in 1 turn. Newly built ships start **landed** on the producing planet and are hidden from aliens (unless another species populates the same planet).

| Min MA | Abbr | Class | Tonnage | Cargo Cap | FTL Cost | Sub-Light Cost |
|---:|:---|:---|---:|---:|---:|---:|
| 2 | `PB` | Picketboat | 10,000 | 1 | 100 | 75 |
| 4 | `CT` | Corvette | 20,000 | 2 | 200 | 150 |
| 10 | `ES` | Escort | 50,000 | 5 | 500 | 375 |
| 20 | `FF` | Frigate | 100,000 | 10 | 1000 | 750 |
| 30 | `DD` | Destroyer | 150,000 | 15 | 1500 | 1125 |
| 40 | `CL` | Light Cruiser | 200,000 | 20 | 2000 | 1500 |
| 50 | `CS` | Strike Cruiser | 250,000 | 25 | 2500 | 1875 |
| 60 | `CA` | Heavy Cruiser | 300,000 | 30 | 3000 | 2250 |
| 70 | `CC` | Command Cruiser | 350,000 | 35 | 3500 | 2625 |
| 80 | `BC` | Battlecruiser | 400,000 | 40 | 4000 | 3000 |
| 90 | `BS` | Battleship | 450,000 | 45 | 4500 | 3375 |
| 100 | `DN` | Dreadnought | 500,000 | 50 | 5000 | 3750 |
| 110 | `SD` | Super Dreadnought | 550,000 | 55 | 5500 | 4125 |
| 120 | `BM` | Battlemoon | 600,000 | 60 | 6000 | 4500 |
| 130 | `BW` | Battleworld | 650,000 | 65 | 6500 | 4875 |
| 140 | `BR` | Battlestar | 700,000 | 70 | 7000 | 5250 |

- **Transports (`TRn` / `TRnS`):** Any `n >= 1`, tonnage = `10,000 * n`, min MA = `2 * n`.
  - Carrying Capacity: `(10 + floor(n / 2)) * n`.
  - FTL Cost: `100 * n`; Sub-Light Cost: `75 * n`.
  - Combat effectiveness: ~1/10 of a warship of the same tonnage.

### 5.2 Starbases (`BAS`)
- Built/incremented in multiples of `10,000` tons (`cost = 100` per 10,000 tons; payment amount mandatory and must be a multiple of 100).
- Max tonnage: `5000 * MA`.
- Carrying Capacity: `tonnage / 1000`.
- Combat effectiveness: equal to a warship of the same tonnage.
- Built in orbit around producing planet (or via `BASE` using `SU`: in orbit around source's planet, or in deep space **only if** sector has no star system). Cannot receive `DEEP` orders. Can be towed via `ORBIT` (within system) or `MOVE` (1 parsec) or use `WORMHOLE`. Cannot use `PJUMP`.
- Effective age: weighted average of all tonnage additions.

### 5.3 Items & High-Tech Catalog

| Abbr | Name | Min Tech | Cost | Cargo | Notes |
|:---|:---|:---|---:|---:|:---|
| `RM` | Raw Material Unit | — | — | 1 | Produced by mining; recycles at 5:1 EU |
| `CU` | Colonist Unit | — | 1 | 1 | Uses 1 available pop; cannot `IBUILD` |
| `IU` | Colonial Mining Unit | — | 1 | 1 | Installs with 1 `CU` -> +0.1 MiningBase |
| `AU` | Colonial Manufacturing Unit | — | 1 | 1 | Installs with 1 `CU` -> +0.1 MfgBase |
| `PD` | Planetary Defense Unit | — | 1 | 3 | Uses 1 available pop; combat = 50t warship; siege = 2000t; no aging; cannot `IBUILD` |
| `SU` | Starbase Unit | `MA >= 20` | 110 | 20 | `BASE [n] <src>, <BAS>`: +10,000t/unit (Pre-Dep) |
| `DR` | Damage Repair Unit | `MA >= 30` | 50 | 1 | Consumed by `REPAIR`; age reduction = `floor(160000 * N / tonnage)` |
| `GU1`–`GU9` | Aux Gun Unit Mk 1–9 | `ML >= 10*k` | `250*k` | `5*k` | Warships only; adds firepower of `50,000*k` ton ship (additive firepower, not tonnage) |
| `SG1`–`SG9` | Aux Shield Gen Mk 1–9 | `LS >= 10*k` | `250*k` | `5*k` | Warships only; adds shield power of `50,000*k` ton ship (additive shield power, not tonnage) |
| `FS` | Fail-Safe Jump Unit | `GV >= 20` | 25 | 1 | Auto-consumed on jump mishap to reroll |
| `JP` | Jump Portal Unit | `GV >= 25` | 100 | 10 | On `BAS`; max ship tonnage = `10,000 * count` |
| `FM` | Forced Misjump Unit | `GV >= 30` | 100 | 5 | On `BAS`; combat auto-fire; max target = `10,000 * count` |
| `FJ` | Forced Jump Unit | `GV >= 40` | 125 | 5 | On `BAS`; non-lethal short-range counterpart to `FM` |
| `GT` | Gravitic Telescope | `GV >= 50` | 500 | 20 | On `BAS`; `TELESCOPE` range = `min(floor(count/2), floor(GV/10))` |
| `FD` | Field Distortion Unit | `LS >= 20` | 50 | 1 | Active iff count == `tonnage / 10,000` |
| `TP` | Terraforming Plant | `BI >= 40` | `floor(50000 / BI)` | 100 | Consumed by `TERRAFORM`; `LSN` plants fully terraform |
| `GW` | Germ Warfare Bomb | `BI >= 50` | 1000 | 100 | Used in `ENGAGE 6` combat |

### 5.4 Aging, Upgrades & Field Repairs
- **Aging:** Ships and starbases age `+1` per turn after completion. Max non-destroyed age is `49`; reaching `50` in combat destroys the ship. Other items (including `PD`) do not age.
- **Age penalty:** Every operation's probability of success, weapon firepower, and shield absorption is reduced by `2 * age` percent (i.e., multiplied by `(100 - 2 * age) / 100`).
- **Upgrade (`UPGRADE` in Production):** Ship/starbase must be in same sector as producing planet; cannot both jump and upgrade in the same turn.
  - `AgeReduction = floor(40 * AmountSpent / OriginalCost)`
  - `Cost = ceil(DesiredAgeReduction * OriginalCost / 40)` (for `BAS`, `OriginalCost = tonnage / 100`).
  - Omitting amount reduces age to `0` (then end-of-turn aging brings it to `1`).
- **Field Repair (`REPAIR` in Pre-Departure or Post-Arrival):**
  - `REPAIR <ship|base>[, n]`: consumes `n` onboard `DR`s (`0` = all onboard up to age 0; omitted = the count needed for age 0, or every `DR` aboard with a warning if there are fewer). It is refused only when the ship has no `DR`s. `AgeReduction = floor(160,000 * N / tonnage)`, clamped to age `>= 0`.
  - `REPAIR` and `UPGRADE` refuse a ship or starbase whose age is below 1.
  - `REPAIR <x y z> [target_age]`: pools `DR`s from all ships/starbases/transports in sector, repairing most heavily damaged first down to `target_age` (default `0`).

### 5.5 Recycling (`RECYCLE` in Production)
- Item/ship/starbase must be on or orbiting the producing planet. Cannot jump and recycle in same turn.
- Cannot recycle `MiningBase` or `ManufacturingBase`.
- Cargo on a recycled ship is transferred to the planet first (not auto-recycled).
- Recycling `CU` or `PD` restores `available_population` by the recycled count.
- **EU payout** (added to the treasury immediately; on the homeworld it also raises the planet's EU limit for its later orders this turn, but on a colony it does not raise the colony's cap, §4.3):
  - `RM`: `floor(qty / 5)` (5:1).
  - Other non-aging items: `floor(OriginalCost / 2)`.
  - Ships under construction: `floor(AmountSpentSoFar / 2)`.
  - Completed ships & starbases: `floor((3 * OriginalCost / 4) * (60 - age) / 50)`.

### 5.6 Interspecies Construction (`IBUILD` / `ICONTINUE` in Production)
- Requires `MA >= 25`. Target species must be met and **not** `ENEMY`.
- Cannot `IBUILD` `CU` or `PD`.
- Must complete in the current turn (no partial ships; `BAS` still requires tonnage spend multiple of 100).
- **Premium:** `+10%` (**round up**) of **total** item/ship/starbase value (for `ICONTINUE`, 10% of full total value, not just remaining cost).
- `ICONTINUE` only works on a ship/starbase currently owned by the builder (can be used on a starbase previously received from another species).
- Completed ships/starbases are placed in orbit around the producing planet and ownership transfers to recipient.
- Other items are added to recipient's colony inventory on the same planet (if recipient has no name for that planet, auto-executes `NAME` using builder's planet name).
- Tech-dependent costs (e.g., `TP`) use **builder's** tech; items/ships always **operate** at **owner's** tech.
- `IBUILD` of a ship refuses an amount ("Amount to spend may not be specified."). `IBUILD` cannot build `RM`, and neither can `BUILD`.
- **Known defect:** when `CONTINUE` or `ICONTINUE` names a ship without its class abbreviation, the engine checks maximum tonnage, and computes a transport's `ICONTINUE` premium, with the tonnage left over from an earlier order instead of the ship's own.

### 5.7 `DEVELOP` Command (Production)
- Modes:
  1. `DEVELOP [limit] <PL colony>, <ship>`: fills the ship's remaining cargo with balanced `CU`/`IU`/`AU` (or `CU` only if normal colony has enough projected next-turn production to build its own `IU`/`AU`, and auto-generates build orders for the colony; `CU`+`AU` for resort; `CU`+`IU` for mining; uncolonized planets only supported as normal colonies). Any ship may be named; its capacity is worked out as a transport, starbase or warship. The cargo is loaded onto the ship when the order runs if the ship is in the producing planet's sector; otherwise it stays on the producing planet. A next-turn `JUMP` order to the colony is generated if the ship is in sector.
  2. `DEVELOP [limit] <PL colony>` (same sector): uses producing planet's remaining available pop, auto-transfers to colony, generates next-turn `INSTALL` order.
  3. `DEVELOP [limit]` (no target, on normal colony): uses own remaining available pop, builds `CU` + balanced `IU`/`AU`, generates next-turn `INSTALL` order. Forbidden on mining/resort colonies.
- Forbidden on homeworld unless bombed (up to original base).
- `limit` omitted -> spends EUs if needed; `limit == 0` -> spends only planet balance (no EUs).

---

## 6. Movement, Transfers & Visibility

### 6.1 Interstellar Movement (Jumps Phase)
- Jump-phase orders refuse only ships under construction. Ships built by `BUILD` do not exist yet during the Jumps phase, but a starbase created by a Pre-Departure `BASE` order is in orbit or deep space and can `MOVE` or `WORMHOLE` the same turn.
- **`JUMP <ship>, <x y z | PL name>`:** FTL ships only. To `PL name` -> arrives in orbit around planet; to `x y z` -> arrives in deep space.
- **Mishap Probability:**
  `chance = floor(100 * Distance^2 / GV)` in hundredths of a percent, capped at 100%. The age penalty then reduces the success chance: `success -= floor(2 * age * success / 100)`.
  - If first check fails -> mishap:
    - If ship carries `FS` (Fail-Safe Jump Unit): destroy 1 `FS` and reroll (repeats while `FS` remain).
    - Otherwise, roll a **second check** with the same probability: if second check also fails -> ship self-destructs; else -> mis-jump.
    - A ship that is being forced to jump (§7.3) skips the second check and always self-destructs.
  - **Mis-jump arrival:** on each axis, `coord = target - rnd(d) + rnd(d)`, where `d = max(floor(2 * chance * |Δaxis| / 10000), 3)`. Each coordinate is clamped to `0..2*radius-1`, and a result equal to the intended destination is rolled again.
- **`WORMHOLE <ship|base>[, PL name]`:** Requires natural wormhole at current sector. Only FTL travel method for starbases. 0% mishap probability. Optional `PL name` puts the ship in orbit if the planet is at the exit sector. If it is not, the engine warns "Destination planet is not at other end of wormhole!" and the ship still jumps, arriving in deep space. Only ships under construction are refused.
- **`PJUMP <ship>, <x y z | PL name>, <BAS portal>`:** Uses Jump Portal starbase (`max_tonnage = 10,000 * JP_count`, single starbase only; cannot combine across starbases). Works for sub-light and FTL ships (not starbases). Uses **starbase's age** and **starbase owner's `GV`** for mishap probability; only the jumping ship can mis-jump/self-destruct; only `FS` on the jumping ship apply.
  - The species' own portal is accepted wherever it is; it need not be in the ship's sector.
  - An `ALLY`'s portal must be in the ship's sector and not under construction, and its owner is notified of the use.
- **`MOVE <ship|base>, <x y z>`:** Sub-light move of at most `1` parsec along one axis (`|dx| + |dy| + |dz| <= 1`). A move to the ship's own sector is accepted and puts it in deep space. 0% mishap. 1 per turn. Cannot be `INTERCEPT`ed. A ship that has `MOVE`d cannot `JUMP` that turn or `ORBIT` in Post-Arrival.

### 6.2 Intra-System Movement (`LAND`, `ORBIT`, `DEEP`)
- Allowed in Pre-Departure or Post-Arrival; ship must be in same sector as planet.
- `LAND` / `ORBIT` accept planet name or planet number; if omitted, uses ship's current orbiting/landed planet.
- `DEEP` moves ship to deep space; forbidden for `BAS`.
- **Landing restrictions:** Cannot land on uninhabited planets. Can land on own populated planet, or another species' populated planet **only** by planet number and **only** if at least one species populating the planet has declared you `ALLY`. When the landing succeeds, only the allowing species are notified; when it fails, every species that refused is notified. A landing on a besieged planet may be detected by the besieger (§7.5).
- **Picket-duty restriction:** A post-arrival `ORBIT` order is **rejected** for any ship that entered the sector via `MOVE` this turn.

### 6.3 Transfers (`TRANSFER` & `BUILD` Auto-Transfer)
- `TRANSFER <n> <ab> <src>, <dst>` (Pre-Departure or Post-Arrival): between any two ships/starbases/planets in the same sector. Planets must be specified by `PL name`. Unlimited per turn.
- Post-Arrival `TRANSFER` may go to any planet, including one the species has not populated, so a colony can be started in Post-Arrival ([sidereal#2](https://github.com/mdhender/sidereal/issues/2), [fh#111](https://github.com/playbymail/fh/issues/111), [Far-Horizons#28](https://github.com/playbymail/Far-Horizons/issues/28)).
- **`BUILD <n> <ab> <PL|ship>`** (optional auto-transfer): the transfer happens during production, right after the build.
  - A ship destination must already be in the producing planet's sector and not under construction. The transfer fills up to the available cargo capacity silently (no error on a partial or failed transfer).
  - A planet destination in the same sector need not be populated, so the transfer can start a new colony. It is ignored if either planet is under siege.

### 6.4 Visibility, Scans, Telescopes & Field Distortion
- **Automatic sector presence detection:** Any species with a ship or populated planet in a sector automatically sees:
  - Alien ships/starbases in orbit or deep space.
  - Non-hidden alien colonies and their approximate `MiningBase + ManufacturingBase`.
  - **Hidden from aliens:** Landed ships and ships under construction on a planet where the alien has no population; hidden colonies (`HIDE`).
  - **Shared planet rule:** If two species both have population on the same planet, ALL ships (landed or under construction), `PD`, and colonies on that planet are visible to both.
- **`SCAN <ship>`** (Pre-Departure or Post-Arrival): returns physical planet table + LSN + presence of natural wormhole (not exit coordinates) for ship's current sector.
- **`TELESCOPE <BAS>`** (Post-Arrival, 1/turn/base):
  - Range = `min(floor(GT_count / 2), floor(GV / 10))` parsecs. There is no `GV` requirement beyond the one for building `GT`s; with `GV < 10` the range is 0 and the order reports that nothing was detected. A base with fewer than 2 `GT`s is refused.
  - Covers sectors whose squared distance is at most `range^2`. The base's own sector is never observed.
  - Detects alien ships/starbases in orbit/deep space (including empty sectors), populated planets (with approximate economic base; may detect `HIDE` colonies), and `GT` count on detected alien starbases.
  - **Detection chance** (percent): planet = `GV + GT_count + floor((industry - 500) / 20)` with `industry = 10 * (MiningBase + ManufacturingBase)`, divided by 10 if the colony is hiding or hidden; ship = `GV + GT_count + tonnage / 10,000 - 10`, doubled for starbases and `floor(×3/2)` for transports. **Cannot** detect landed ships, ships under construction, or field-distorted ships/starbases.
  - **Counter-detection:** Checked once per orbiting ship/starbase the telescope actually detected (not planets or landed ships):
    - Normal ship/base: `P_detect% = 2 * (target.GV - observer.GV)` (if `<= 0`, 0%).
    - Base with `NGT` telescopes (all `GT`s count): `P_detect% = 2 * NGT + 2 * (target.GV - observer.GV)`.
    - If detected, watched species learns observer's telescope sector; observer is not notified.
- **Field Distortion (`FD`, `LS >= 20`):**
  - Active on a ship/starbase iff `FD_count == tonnage / 10,000` **and** ship is not landed.
  - Shown to others as `<class> ???` with the age omitted: warships as their class abbreviation (sub-light `S` stripped), transports as `TR<n> ???`, starbases as `BAS ???`.
  - The owner is shown as `SP <id>`, where `id = (LS % 5 + 3) * (4 * i + j) + (LS % 11 + 7)`, `i = n & 0xF`, `j = (n >> 4) & 0xF`, `n` is the species number and `LS` is the species' level at the start of the turn. The id changes when `LS` changes; collisions are possible.
  - Invisible to `TELESCOPE`. Treated as `ENEMY` for `INTERCEPT`.
  - **In combat:** Active only if **all** of the species' ships/starbases in the sector are field-distorted **and** the species has no populated planets in the sector. Enemy chance-to-hit is multiplied by `3/4` before the `2..98` clamp.
  - **Loss of distortion:** If any active `FD` unit is destroyed by damage passing through shields (or ship is destroyed in combat/intercept/ambush), true ship/species identity is revealed. Besieging does not reveal it; the siege report shows the besieger's real species name.

---

## 7. Warfare & Combat

### 7.1 Battle Setup & Engagement Options
- `BATTLE <x y z>` sets sector context for subsequent combat orders (`ENGAGE`, `ATTACK`, `HIJACK`, `HIDE`, `TARGET`, `WITHDRAW`, `HAVEN`, `SUMMARY`).
- **Battle participants:** Any ship at the fight's location counts as an attacking or defending unit, transports included, so transports alone can fight. Salvage of a disbanded colony takes no part.
- **Engagement options (`ENGAGE <opt> [planet_no]`):**
  - `0` — Defense in-place (default if no `ENGAGE` given). Fight only if attacked at current location.
  - `1` — Deep space defense. Defend only if attacked; intercept attacker in deep space to keep fight away from planets.
  - `2 <p>` — Planet defense for planet `p`.
  - `3` — Deep space attack. Fight enemy in deep space (no battle if enemy does not meet in deep space).
  - `4 <p>` — Planet attack on planet `p` (military targets: ships, starbases, `PD`; minimizes civilian damage).
  - `5 <p>` — Planet bombardment on `p` (Combat phase only): `4`, then bombard population/infrastructure.
  - `6 <p>` — Germ warfare on `p` (Combat phase only): `4`, then deploy all present `GW` bombs.
  - `7 <p>` — Besiege `p` (Combat phase only): `4`, then impose siege.
- **Strike phase restriction:** Options `5`, `6`, `7` are forbidden in `START STRIKES`.
- **Deep space intercept rounds:** If the defender uses deep space defense (`1`) and the attacker attacks a planet (`4`–`7`):
  - If `defender.ML > attacker.ML`: `N = defender.ML - attacker.ML` rounds occur in deep space before battle moves to the planet.
  - Else: `1` round in deep space.
  - With deep space attack (`3`) there is no round limit; the deep-space fight runs to its end.
  - An attacker using `4`–`7` joins the deep-space fight only if it has no populated colony in the sector.

### 7.2 Combat Mechanics
- **Offense/Defense:** Both start at the same base power, which scales superlinearly with single-ship tonnage (1 large ship >> multiple small ships of equal total tonnage).
  - Transports: offense and defense `/10`. Warships (not transports or starbases): plus additive `GU`/`SG` units. `PD`s fight as one unit of `floor(PD_count / 200) * 10,000` tons (50 tons each), at least 10,000 tons if there is any `PD`.
  - Age penalty: `-floor(age * x / 50)` on both.
  - Then `offense += floor(ML * offense / 50)` and `defense += floor(LS * defense / 50)`.
  - Shots per round: `min(floor(offense / 1500) + 1, 5)`, or `0` if `ML == 0` or offense is 0. Each shot does `2 * offense / shots` damage.
- **Damage:** Applied as ship age increase; `age >= 50` = destroyed. Damage passing through shields may silently destroy cargo (including `DR`, `FD`, etc.).
- **Surprise:** A species is open to surprise unless it was attacked directly by a non-ally or issued `BATTLE` at that sector. An attacker that is a declared `ALLY` of its target gets 1 free round with the defender's shields down, and its hit chance is doubled during it. A species with no orders that is pulled into the battle as an ally of an attacked species stays open to surprise even though its attacker is not its ally. A field-distorted attacker never surprises.
- **`TARGET <1|2|3|4>`:** Favor `1`=warships, `2`=transports, `3`=starbases, `4`=PD (last `TARGET` per battle wins). A chosen unit that is not the favored kind is skipped 75% of the time, so fire still falls on other targets.
- **Transports in combat:** a transport is fired on only 1 time in 10 unless the attacker's `TARGET` is `2`, and fires only 1 time in 10 itself.
- **`HIDE <ship>` (Combat/Strikes):** Landed ships only (ignored if orbiting/deep). Ship stays out of battle (and subsequent bombardment/siege) unless owner starts losing. Hidden transports cannot be targeted until owner starts losing.
- **`HIJACK <sp | SP n | 0>`:** Like `ATTACK`, but hijacking species fights at **25%** normal offensive and defensive capability (applies to **all** of that species' combat in that battle even if also `ATTACK`ing another species; full strength resumes for post-combat bombardment/siege). "Destroyed" enemy ships/cargo are captured and auto-sold for their normal `RECYCLE` EU value. `PD` cannot be hijacked (destroyed instead).
- **`WITHDRAW <n1> <n2> <n3>`** (default `0 100 100`) & **`HAVEN <x y z>`**:
  - `n1` = max transport age (`0` = withdraw only with fleet); `n2` = max warship age; `n3` = max fleet loss % (destroyed + withdrawn; `0` = withdraw ASAP).
  - A ship withdraws when `age > n2` (or `n1`) or `fleet_loss% > n3`. Ships are destroyed at age 50 and fleet loss never exceeds 100%, so with the defaults no ship withdraws unless the species gives `WITHDRAW`.
  - Only FTL ships withdraw; sub-light ships and starbases never do.
  - Withdrawing ships jump to `HAVEN` (or random nearby sector if none); explicit `JUMP` orders ignored. Strike-phase withdrawals are tagged `WD` and auto-jump in next turn's Jump phase. Withdrawn and forced-jumped ships count as having jumped, so `INTERCEPT` can catch them.
- **`SUMMARY`:** Omits misses and non-lethal hits from combat log.

### 7.3 Forced Misjump (`FM`) & Forced Jump (`FJ`) Units
- Carried on `BAS`, used automatically during combat (cannot target starbases; single starbase only; max target tonnage = `10,000 * unit_count`; ship against ship only).
- **Use chance:** before each shot, the starbase tries its units with probability `50 * attacker.GV / (attacker.GV + attacker.ML)` percent. If it carries both kinds, a coin flip picks `FJ` or `FM`. A failed attempt does not use up the shot.
- **Success probability:** `2 * (attacker.GV - target.GV) + 2 * excess_units` percent, where `excess_units = unit_count - target_tonnage / 10,000` (can be negative before excess units).
- `FM`: forces target to random `(x, y, z)` in `[0..99]^3`. On a mishap with no `FS` left, a forced-jumped ship always self-destructs (§6.1); `FS` helps only against self-destruction.
- `FJ`: short-range controlled jump (normally non-lethal).
- Strike-phase forced jumps are tagged `FJ` and auto-jump in next turn's Jump phase (explicit `JUMP` ignored).

### 7.4 Annihilation: Bombardment & Germ Warfare
- Triggered after all defender ships, starbases, and `PD` at planet `p` are destroyed.
- **Bombardment (`ENGAGE 5`):** Reduces population and mining/manufacturing bases based on attacker firepower vs. planet population/infrastructure. Weak firepower can do nothing ("Damage due to bombardment was insignificant."). A total wipe-out also deletes all of the owner's ships at that planet.
- **Germ Warfare (`ENGAGE 6`):** `BI >= 50` is needed only to build `GW` bombs; using them has no tech check.
  - Each `GW` bomb present rolls independently: `P_success% = 50 + 2 * (attacker.BI - defender.BI)`.
  - If >= 1 bomb succeeds: defender population and mining/manufacturing bases on planet are completely destroyed, along with the colony's ships at the planet. The attacker loots `10` EUs per `1.0` of mining plus manufacturing base (`×5` on a homeworld). The planet may be colonized next turn.
- **Homeworld recovery:** A bombed homeworld may be recolonized by its original species (and targeted by `DEVELOP`) up to its highest historical economic base.

### 7.5 Siege & Assimilation
- **Siege (`ENGAGE 7`, Combat phase only):** Must be re-issued every turn (forgets prior sieges at combat start). Besieging ships must remain in sector all turn (cannot jump/withdraw). Requires >= 1 warship or starbase (PD alone cannot besiege).
- **Effectiveness** (capped at **95%**):
  ```
  ProductionBase = (MI * MiningBase) + (MA * ManufacturingBase)
  Effectiveness  = (EffectiveTonnage * attacker.ML) / (ProductionBase * (defender.ML + 1))
  ```
  - Warship: `100%` tonnage; Starbase: `25%` tonnage; Transport: `0`; Besieger's `PD` on besieged planet: `2000` tons each.
  - Multi-planet siege by same ship: divide ship's effectiveness by its number of siege records, which is one per besieged colony (one per defending species), not one per planet.
- **Siege Effects:**
  - Defender's spendable production reduced by `Effectiveness%`; `25%` of lost production goes to besieger(s) as EUs (split by relative effectiveness).
  - Detection probability `P_det = Effectiveness%`:
    - `BAS` construction: **100%** detected and destroyed.
    - Ship construction (even partial): `P_det` -> destroyed.
    - `PD` construction: `P_det` -> all `PD` on planet destroyed.
    - If a besieger also has population on the planet, ships already under construction when the siege began are each detected and destroyed with probability `P_det`.
    - Other items: never detected.
    - Planet-to-planet `TRANSFER` with a besieged planet: detected if either planet's roll succeeds -> items destroyed. Transfers between a ship and a planet are never checked.
    - `SEND` EUs: never detected.
    - Secret `LAND` on besieged planet: `P_det` -> besieger notified of landing (ship not shown in report); owner told detected / not detected / may have been detected.
    - **Timing:** Combat marks a newly besieged colony with an effectiveness of `1%`; Production replaces it with the real value. So Pre-Departure `LAND` and `TRANSFER` checks use `1%` on the first turn of a siege, and last turn's value if the siege lapsed. Post-Arrival checks use the current value.
  - Besieged planet cannot `HIDE`, `DISBAND`, `AMBUSH`, `INTERCEPT`, or `BUILD` auto-transfer to/from another planet.
- **Assimilation** (colonies only, never homeworlds; decided during the defender's production):
  - Population counted on each side = `MiningBase + ManufacturingBase + IU and AU waiting to be installed`, with anything over 200.0 counting at 5%. Available population, `CU` and `PD` do not count.
  - Triggers when `SiegeEffectiveness == 95%`, at least one besieger has a colony on the same planet, and `floor(defender_pop / besiegers_pop) < 5`.
  - Each besieging species with population on the planet receives, in proportion to its share of the besiegers' population: **50%** of its share of the defender's mining and manufacturing bases (including uninstalled `IU`/`AU`) and its full share of the shipyards. The bases are added in the Finish phase.
  - The besieged colony is reset to an empty colony record; its inventory is destroyed, not transferred.

### 7.6 Ambush (`AMBUSH <n>` in Production + `START STRIKES`)
- Forbidden on besieged planets. Cumulative across the species' planets in the sector. Each species ambushes on its own with its own amount; amounts are not pooled across species.
- Fires in **Strike Phase** before normal combat against every species the ambusher is fighting there. That includes species it attacks with `BATTLE` and `ATTACK`, and also the attacker of an ally it is drawn in to defend, even if the ambusher gave no Strike orders. Wasted if no enemy is present.
- **Effective Aging added to each enemy ship** (age `> 49` = destroyed). With tonnage in units of 10,000 tons:
  ```
  E   = 10 * W + T          (W = enemy non-transport ships, starbases included; T = enemy transports)
  inc = floor(10 * TotalSpent / E)
  inc = floor(F * inc / E)  (F = ambusher's own ships at the location, excluding transports and starbases)
  ```
  - If `inc < 1` the ambush is "completely ineffective".
  - The ambush is applied once for each species the ambusher fights, and each application ages every ship of every enemy species. With `k` enemy species each ship ages `k * inc`.
  - **Wormhole doubling:** a ship flagged as having arrived by natural wormhole ages `2 * inc`. The flag is set in the Finish phase, so it applies to ships that came through a wormhole the previous turn, not ships arriving this turn.

### 7.7 Interception (`INTERCEPT <n>` in Production)
- Forbidden on besieged planets. Cumulative across own planets in sector; **not** combined across different species. Unused funds do not carry over.
- Executes right after the intercepting species' own production orders against ships of `ENEMY` species (plus any **field-distorted** ship) that entered the sector this turn via `JUMP`, `PJUMP`, or `WORMHOLE` (**never** `MOVE`).
- Eligible arriving ships are selected in **random order** one by one:
  - **Size caps** (waived completely if ship entered via **natural wormhole**): max `50,000` tons for warships, `200,000` tons for transports. Selecting a ship over the cap **immediately terminates** interception.
  - **Destroy cost:** Warship = `tonnage / 100` (`100 * tonnage / 10,000`); Transport = `tonnage / 1000` (1/10 of warship).
  - If `remaining_funds >= cost`: ship is destroyed, `remaining_funds -= cost`, continue.
  - If `remaining_funds < cost`: **immediately terminate** interception (remaining funds wasted).
- Destroyed ships are reported to owner as disappeared without a trace; failed interceptions are unreported to target.

---

## 8. Research, Knowledge, Terraforming & Misc

### 8.1 Research (`RESEARCH <n> <tech>` in Production)
- Spends `n` (`RM` + `PCap` / EUs) on `tech` (`MI|MA|ML|GV|LS|BI`). Tech gains apply species-wide. The order also accepts `RESEARCH <tech> <n>`.
- `n == 0` spends the planet's whole remaining balance. If funds are short, the engine substitutes the most it can spend, with a warning.
- Refused when the tech level is `0` and the species has no knowledge of it from `TEACH`. With knowledge above `0`, research works from level `0`, and the first level is free (`0^2 = 0`).
- **With transferred knowledge (`TEACH`):** Deterministic, 25% discount per level while `current_level < knowledge_level`:
  `Cost(L -> L+1) = L^2 - floor(L^2 / 4)` (e.g., `19 -> 20`: `361 - 90 = 271`).
  These levels are bought immediately and take effect when the species' production ends. The loop stops at `knowledge_level` or as soon as the funds left cannot buy the next level; whatever is left becomes experience points (below).
- **Unaided research** buys experience points (`EPs`) for the tech. Levels change only in the Finish phase, and unspent EPs carry over to later turns. With old level `L` and `EPs` banked:
  1. `j` = the level the EPs would reach at `L^2` per level with no randomness.
  2. Half of that increase, `floor((j - L) / 2)` levels, is granted outright, paying `level^2` EPs each.
  3. The remaining EPs are spent in chunks of `level` EPs; each chunk raises the level by 1 with probability `1 / level`.
  4. If `L > 50`, the result is capped at `j + 1`.
- **Private sector:** each turn, each tech above `0` gains `+1` with probability `1/6`, whether or not the species researched it (subject to the cap in step 4).

### 8.2 Knowledge Transfer (`TEACH <tech> [max_level] SP <name>`)
- Post-Arrival only. Recipient must be met and not `ENEMY`.
- Raises recipient's `knowledge_level` for `tech` up to `min(donor.tech, max_level)` (defaults to `donor.tech`). Unlimited per turn.
- The order also accepts `TEACH [max_level] <tech> SP <name>`. In that form the engine caps the level with the donor's `MI` level, not the taught tech's level (the C engine reads an uninitialized variable there).
- Knowledge arrives in the Finish phase, after research has raised tech levels, so it can only discount `RESEARCH` from the next turn onward.
- Not logged on donor report; logged on recipient report only if it raises recipient's knowledge level above `max(tech_level, knowledge_level)`.

### 8.3 Tech Estimation (`ESTIMATE SP <name>`)
- Production phase. Cost = `25`. Target must be met. Returns estimates of all 6 tech levels.
- For each tech, `maxError = max(target.tech - estimator.tech, 1)` and the estimate is uniform in `target.tech ± maxError`. Accuracy therefore improves only until the estimator is within 1 of the target. A target tech of `0` is reported exactly as `0`, and negative estimates are clamped to `0`.

### 8.4 Terraforming (`TERRAFORM [n] PL <name>`)
- Post-Arrival only. No tech check (`BI >= 40` is needed only to build `TP`s). Refused on a home planet.
- Consumes `TP`s from planet inventory (`0` or omitted = all available up to what is needed), always in **multiples of 3**: `plants = floor(min(plants, needed) / 3) * 3`. Fewer than 3 refuses the order. An explicit `n` above the planet's stock refuses the whole order ("doesn't have that many TPs!"); it is not reduced.
- Each 3 `TP`s make one change and lower `LSN` by 3. Takes effect immediately; permanent unless counter-terraformed.
- Full terraforming requires `LSN` plants. Partial terraforming reduces `LSN` in strict priority order:
  1. Eliminate poisonous gases
  2. Add required gas
  3. Modify temperature class toward homeworld
  4. Modify pressure class toward homeworld

### 8.5 Other Operations
- **`SEND <n> SP <name>`** (Pre-Departure or Post-Arrival): transfers `n` EUs (`0` = all) to a met, non-`ENEMY` species. The recipient is credited immediately.
- **`MESSAGE SP <name> ... ZZZ`** (Pre-Departure or Post-Arrival): sends text message to any valid species, met or not; terminated by line starting with `ZZZ`. Messages are delivered in the Finish phase.
- **`NAME <x y z p> PL <name>`** (Pre-Departure or Post-Arrival): names planet `p` at `(x,y,z)` for this species and marks sector as visited. A non-existent planet is refused with "Invalid coordinates in NAME command." An empty name is refused.
- **`VISITED <x y z>`** (Jumps): marks star-bearing sector as visited for `AUTO` scouting; ignored if sector has no star.
- **`DESTROY <ship|base>`** (Pre-Departure or Post-Arrival): destroys ship/starbase and all cargo anywhere; 0 salvage. The name must be spelled exactly.
- **`AUTO`** (Post-Arrival): sets a flag that makes the order template at the end of the species' next report include these extra orders (a species that sends no orders at all also gets a template with `AUTO`):
  1. Transports carrying `CU`s not in home sector, at planet with `base < 200`: `UNLOAD`, `JUMP` back to last `CU`-loading planet, `DEVELOP` at that planet.
  2. `TR1`s: `JUMP` to nearest unvisited star (or `???` if all visited), plus a Post-Arrival `SCAN` unless one of the species' own populated planets is in the destination sector (also emitted when the destination is `???`).
  3. Other FTL ships not under construction, not forced or combat-jumped, and not already given a jump above: `JUMP ???` placeholder. Sub-light ships and starbases get nothing.
  4. Normal colonies and the homeworld with excess `RM` (`RM - PCap`, counting carried-over `RM`): `RECYCLE` the excess rounded down to a multiple of 5.
  5. Colonies with `base < 200` and `available_pop > 0`: `DEVELOP`.
  6. Homeworld / colonies with `base >= 200`: `DEVELOP` for same-sector colonies with `base < 200`.
  7. Starbases: `CONTINUE` up to `MA` tonnage limit.
  8. Ships under construction: `CONTINUE` to finish.
  9. Re-emits `AUTO` for next turn.

---

## 9. Complete Command Reference

| Command | Phase(s) | Arguments | Summary |
|:---|:---|:---|:---|
| `START` | Top-level | `<section>` | Begin section (`COMBAT`, `PRE-DEPARTURE`, `JUMPS`, `PRODUCTION`, `POST-ARRIVAL`, `STRIKES`) |
| `END` | Top-level | `[section]` | End current section |
| `ALLY` | Pre-Dep, Prod, Post-Arr | `SP <name>` | Declare met species ally |
| `ENEMY` | Pre-Dep, Prod, Post-Arr | `SP <name> \| <n>` | Declare species (or all) enemy |
| `NEUTRAL` | Pre-Dep, Prod, Post-Arr | `SP <name> \| <n>` | Declare species (or all) neutral |
| `BATTLE` | Combat, Strikes | `<x y z>` | Set battle sector |
| `ENGAGE` | Combat, Strikes | `<0..7> [p]` | Engagement mode (`5..7` Combat only) |
| `ATTACK` | Combat, Strikes | `SP <name> \| SP <n> \| 0` | Target species / FD id / all enemies |
| `HIJACK` | Combat, Strikes | `SP <name> \| SP <n> \| 0` | Capture ships (25% combat power) |
| `HIDE` | Combat, Strikes | `<ship>` | Hold landed ship in reserve |
| `TARGET` | Combat, Strikes | `<1\|2\|3\|4>` | Prioritize warships/transports/bases/PD |
| `WITHDRAW` | Combat, Strikes | `<n1> <n2> <n3>` | Transport age / warship age / fleet loss % |
| `HAVEN` | Combat, Strikes | `<x y z>` | Withdrawal jump destination |
| `SUMMARY` | Combat, Strikes | — | Abbreviated combat log |
| `NAME` | Pre-Dep, Post-Arr | `<x y z p> PL <name>` | Name planet and mark sector visited |
| `TRANSFER` | Pre-Dep, Post-Arr | `<n> <ab> <src>, <dst>` | Move items within sector |
| `INSTALL` | Pre-Dep | `[<n> <IU\|AU>] PL <name>` | Install `IU`/`AU` with `CU`s (no qty = all) |
| `UNLOAD` | Pre-Dep | `<ship\|base>` | Transfer + install all `CU`/`IU`/`AU` to current planet |
| `LAND` | Pre-Dep, Post-Arr | `<ship>[, <PL\|p>]` | Land on own or ally-permitted planet |
| `ORBIT` | Pre-Dep, Post-Arr | `<ship\|base>[, <PL\|p>]` | Orbit planet (rejected Post-Arr after `MOVE`) |
| `DEEP` | Pre-Dep, Post-Arr | `<ship>` | Move ship to deep space (not `BAS`) |
| `DISBAND` | Pre-Dep | `PL <name>` | Disband colony (not homeworld/besieged) |
| `BASE` | Pre-Dep | `[n] <src>, <BAS>` | Build/expand starbase using `SU`s |
| `REPAIR` | Pre-Dep, Post-Arr | `<ship\|base>[, n] \| <x y z> [age]` | Field-repair using `DR`s |
| `DESTROY` | Pre-Dep, Post-Arr | `<ship\|base>` | Scuttle ship/starbase and cargo |
| `SCAN` | Pre-Dep, Post-Arr | `<ship>` | Scan current star system |
| `SEND` | Pre-Dep, Post-Arr | `<n> SP <name>` | Transfer EUs to non-enemy |
| `MESSAGE` / `ZZZ` | Pre-Dep, Post-Arr | `SP <name>` ... `ZZZ` | Send message to any species |
| `JUMP` | Jumps | `<ship>, <x y z \| PL>` | FTL jump |
| `WORMHOLE` | Jumps | `<ship\|base>[, PL]` | Traverse natural wormhole |
| `PJUMP` | Jumps | `<ship>, <loc>, <BAS>` | Jump via portal starbase |
| `MOVE` | Jumps | `<ship\|base>, <x y z>` | Sub-light move of at most 1 parsec along one axis |
| `VISITED` | Jumps | `<x y z>` | Mark star sector visited |
| `PRODUCTION` | Production | `PL <name>` | Select producing planet |
| `BUILD` | Production | `<n> <ab> [dst] \| <ship>[, n] \| <BAS>, <n>` | Build items, ships, or starbases |
| `CONTINUE` | Production | `<ship>[, n] \| <BAS>, <n>` | Continue ship or expand starbase |
| `IBUILD` | Production | `SP <name>, <n> <ab> \| <ship> \| <BAS>, <n>` | Interspecies build (`MA >= 25`, +10%) |
| `ICONTINUE` | Production | `SP <name>, <ship> \| <BAS>, <n>` | Complete & transfer ship/base (+10% total) |
| `UPGRADE` | Production | `<ship\|base>[, n]` | Reduce age at producing planet |
| `RECYCLE` | Production | `<n> <ab> \| <ship\|base>` | Salvage to EUs |
| `RESEARCH` | Production | `<n> <tech> \| <tech> <n>` | Spend on tech research |
| `DEVELOP` | Production | `[n] [PL [, ship]]` | Auto-build balanced colony units |
| `SHIPYARD` | Production | — | +1 shipyard (cost `10 * MA`, max 1/turn) |
| `HIDE` | Production | — | Hide colony for 1 turn |
| `AMBUSH` | Production | `<n>` | Fund Strike-phase ambush |
| `INTERCEPT` | Production | `<n>` | Fund immediate jump interception |
| `ESTIMATE` | Production | `SP <name>` | Estimate target's 6 tech levels (cost 25) |
| `TEACH` | Post-Arr | `<tech> [n] SP <name> \| [n] <tech> SP <name>` | Transfer tech knowledge to non-enemy |
| `TELESCOPE` | Post-Arr | `<BAS>` | Operate Gravitic Telescope (1/turn/base) |
| `TERRAFORM` | Post-Arr | `[n] PL <name>` | Consume `TP`s (multiples of 3) to lower `LSN` |
| `AUTO` | Post-Arr | — | Add extra orders to next report's order template |
| `TECH` | Post-Arr | — | Accepted but always refused |

---

## Appendix A: Manual rules the engine does not implement

The player manual describes these rules, but the engine (`playbymail/fh`, following the C engine `v7.5.17`) does not carry them out. Each entry gives the manual's rule and the section that describes what the engine does instead.

| Manual rule | Engine behavior |
|:---|:---|
| Post-Arrival `TRANSFER` to a planet is allowed only if the species already populates it; new colonies must be started in Pre-Departure. The check exists but its flag is never set ([sidereal#2](https://github.com/mdhender/sidereal/issues/2), [fh#111](https://github.com/playbymail/fh/issues/111), [Far-Horizons#28](https://github.com/playbymail/Far-Horizons/issues/28)). | Allowed to any planet (§6.3). |
| `BUILD` auto-transfer is equivalent to `BUILD` plus a Post-Arrival `TRANSFER`, with the ship in sector by end of turn. | Transfers during production; can start a colony (§6.3). |
| Names may not start with a digit. | Not enforced (§1.2). |
| Species names should be at least 7 characters. | 5 to 31 characters (§1.2). |
| `ML`, `GV`, `LS` and `BI` sum to exactly 15. | Sum of at most 15 (§3.1). |
| A species with `LS 0` has no defensive shields. | Base shields kept; `LS 0` divides by zero (§3.1). |
| A tech at level 0 cannot be raised by `RESEARCH`. | Allowed once `TEACH` gives knowledge (§8.1). |
| Betrayal also makes the attacking ally's status toward its victim `ENEMY`. | Attacker's statuses never change; third-party allies declare it `ENEMY` (§3.2). |
| Economic efficiency applies to colonies only, not homeworlds. | Applies to every producer on the planet (§4.2). |
| Fleet maintenance above total production is paid from the EU treasury. | Never charged; only drives riots (§4.2). |
| Homeworld bases each grow by about 2% per turn. | 2% of the combined base, split to balance (§4.1). |
| A homeworld's production penalty can come from terraforming it. | A species cannot terraform its own homeworld (§4.2). |
| Resort colonies need `LSN < 6`. | `LSN <= 6` (§4.5). |
| The only production order allowed on a mining colony is `HIDE`. | No order is forbidden; only free orders and `HIDE` succeed (§4.5). |
| Disbanded-colony salvage happens in Post-Arrival. | Finish phase (§4.8). |
| `RECYCLE` EUs can be spent by later orders on the same planet. | Only on the homeworld (§5.5). |
| `DEVELOP` mode 1 needs a transport and loads it at end of production. | Any ship; loaded when the order runs (§5.7). |
| `WORMHOLE` to a named planet needs the planet at the exit. | Warning only; the ship jumps (§6.1). |
| Species that grant and species that deny a `LAND` are both notified. | Granting species only on success, denying species only on failure (§6.2). |
| A species that besieges reveals its field-distorted identity. | No reveal (§6.4). |
| Transports alone cannot start combat. | They can (§7.1). |
| Deep-space intercept rounds are limited with `ENGAGE 1` or `3`. | Only `ENGAGE 1` (§7.1). |
| Surprise happens only when attacked by a declared ally. | Allies pulled into a battle can be surprised (§7.2). |
| `TARGET` concentrates all fire on the chosen kind. | Honored 75% of the time (§7.2). |
| `WITHDRAW` defaults to `0 50 50`. | `0 100 100`; no default withdrawal (§7.2). |
| Bombardment always does some damage. | Can do nothing (§7.4). |
| Siege detection of ship and `PD` construction rises to 95% when the besieger has population on the planet. | Always the siege effectiveness (§7.5). |
| Assimilation counts only installed bases, transfers all inventory, and splits by effectiveness. | Counts uninstalled units, destroys inventory, splits by population (§7.5). |
| Ambush aging is scaled by the ratio of ambushing to ambushed warship tonnage, and amounts pool across collaborating species. | Different ratio, no pooling, applied once per enemy species (§7.6). |
| Ambush fires only if the ambusher gives `BATTLE` and `ATTACK` in Strikes. | Also fires for an ally drawn in to defend (§7.6). |
| Ambush aging doubles for ships arriving through a natural wormhole. | Doubles for ships that arrived the previous turn (§7.6). |
| `TERRAFORM` requires `BI >= 40` and uses any number of `TP`s. | No tech check; `TP`s in multiples of 3 (§8.4). |
| `MESSAGE` goes only to met species. | Any species (§8.5). |
| `AUTO` gives every other ship a `JUMP ???` placeholder. | FTL ships only (§8.5). |
