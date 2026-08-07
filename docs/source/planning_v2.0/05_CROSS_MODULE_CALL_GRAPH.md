# 05 — Cross-Module and Function Call Graph

# 1. Ownership rule

- Destination/provider PM owns the public interface and contract version.
- Source/consumer PM owns adaptation and invocation.
- Cross-module glue is PM work, even when leaf function bodies were implemented by Workers.
- Cross-PM contract changes are registered by the Global Agent before implementation resumes.
- Worker directives include exact direct calls and do not authorize graph changes.

# 2. Module connection registry

| Source | Source PM | Destination | Provider PM | Interface owner | Edge count | Direct function edges |
|---|---|---|---|---|---|---|
| C00 | PM00 | C01 | PM00 | PM00 | 2 | `C00-F02` → `C01-F05`<br>`C00-F03` → `C01-F01` |
| C00 | PM00 | C02 | PM00 | PM00 | 1 | `C00-F05` → `C02-F01` |
| C00 | PM00 | C05 | PM01 | PM01 | 1 | `C00-F08` → `C05-F03` |
| C00 | PM00 | C22 | PM04 | PM04 | 1 | `C00-F05` → `C22-F01` |
| C02 | PM00 | C01 | PM00 | PM00 | 2 | `C02-F05` → `C01-F31`<br>`C02-F06` → `C01-F33` |
| C02 | PM00 | C03 | PM01 | PM01 | 8 | `C02-F08` → `C03-F05`<br>`C02-F09` → `C03-F01`<br>`C02-F10` → `C03-F04`<br>`C02-F11` → `C03-F02`<br>`C02-F12` → `C03-F03`<br>`C02-F13` → `C03-F06`<br>`C02-F14` → `C03-F07`<br>`C02-F16` → `C03-F09` |
| C02 | PM00 | C04 | PM01 | PM01 | 5 | `C02-F71` → `C04-F09`<br>`C02-F72` → `C04-F01`<br>`C02-F73` → `C04-F08`<br>`C02-F74` → `C04-F02`<br>`C02-F75` → `C04-F03` |
| C02 | PM00 | C06 | PM00 | PM00 | 1 | `C02-F56` → `C06-F10` |
| C02 | PM00 | C07 | PM01 | PM01 | 1 | `C02-F15` → `C07-F09` |
| C02 | PM00 | C08 | PM07 | PM07 | 7 | `C02-F16` → `C08-F05`<br>`C02-F59` → `C08-F01`<br>`C02-F60` → `C08-F02`<br>`C02-F61` → `C08-F03`<br>`C02-F62` → `C08-F04`<br>`C02-F63` → `C08-F10`<br>`C02-F64` → `C08-F11` |
| C02 | PM00 | C09 | PM02 | PM02 | 7 | `C02-F25` → `C09-F12`<br>`C02-F26` → `C09-F01`<br>`C02-F27` → `C09-F11`<br>`C02-F28` → `C09-F02`<br>`C02-F29` → `C09-F03`<br>`C02-F30` → `C09-F04`<br>`C02-F31` → `C09-F05` |
| C02 | PM00 | C10 | PM02 | PM02 | 6 | `C02-F17` → `C10-F01`<br>`C02-F18` → `C10-F02`<br>`C02-F19` → `C10-F05`<br>`C02-F20` → `C10-F06`<br>`C02-F21` → `C10-F07`<br>`C02-F23` → `C10-F11` |
| C02 | PM00 | C18 | PM03 | PM03 | 4 | `C02-F33` → `C18-F07`<br>`C02-F34` → `C18-F04`<br>`C02-F35` → `C18-F05`<br>`C02-F36` → `C18-F06` |
| C02 | PM00 | C19 | PM03 | PM03 | 2 | `C02-F22` → `C19-F04`<br>`C02-F24` → `C19-F08` |
| C02 | PM00 | C20 | PM05 | PM05 | 5 | `C02-F41` → `C20-F11`<br>`C02-F42` → `C20-F01`<br>`C02-F43` → `C20-F07`<br>`C02-F44` → `C20-F08`<br>`C02-F45` → `C20-F13` |
| C02 | PM00 | C21 | PM05 | PM05 | 9 | `C02-F46` → `C21-F07`<br>`C02-F47` → `C21-F08`<br>`C02-F48` → `C21-F09`<br>`C02-F65` → `C21-F12`<br>`C02-F66` → `C21-F01`<br>`C02-F67` → `C21-F13`<br>`C02-F68` → `C21-F02`<br>`C02-F69` → `C21-F14`<br>`C02-F70` → `C21-F05` |
| C02 | PM00 | C23 | PM04 | PM04 | 5 | `C02-F32` → `C23-F08`<br>`C02-F37` → `C23-F04`<br>`C02-F38` → `C23-F06`<br>`C02-F39` → `C23-F07`<br>`C02-F40` → `C23-F05` |
| C02 | PM00 | C24 | PM07 | PM07 | 1 | `C02-F55` → `C24-F09` |
| C02 | PM00 | C25 | PM06 | PM06 | 5 | `C02-F49` → `C25-F03`<br>`C02-F50` → `C25-F04`<br>`C02-F51` → `C25-F05`<br>`C02-F52` → `C25-F07`<br>`C02-F53` → `C25-F11` |
| C02 | PM00 | C26 | PM06 | PM06 | 1 | `C02-F54` → `C26-F01` |
| C02 | PM00 | C28 | PM07 | PM07 | 1 | `C02-F58` → `C28-F01` |
| C03 | PM01 | C01 | PM00 | PM00 | 9 | `C03-F01` → `C01-F06`<br>`C03-F02` → `C01-F07`<br>`C03-F02` → `C01-F08`<br>`C03-F03` → `C01-F09`<br>`C03-F04` → `C01-F07`<br>`C03-F04` → `C01-F36`<br>`C03-F05` → `C01-F10`<br>`C03-F09` → `C01-F07`<br>`C03-F09` → `C01-F06` |
| C03 | PM01 | C04 | PM01 | PM01 | 1 | `C03-F06` → `C04-F04` |
| C03 | PM01 | C05 | PM01 | PM01 | 4 | `C03-F02` → `C05-F03`<br>`C03-F06` → `C05-F01`<br>`C03-F06` → `C05-F04`<br>`C03-F08` → `C05-F04` |
| C03 | PM01 | C06 | PM00 | PM00 | 1 | `C03-F07` → `C06-F01` |
| C03 | PM01 | C10 | PM02 | PM02 | 1 | `C03-F10` → `C10-F02` |
| C03 | PM01 | C22 | PM04 | PM04 | 2 | `C03-F08` → `C22-F03`<br>`C03-F08` → `C22-F04` |
| C04 | PM01 | C01 | PM00 | PM00 | 7 | `C04-F01` → `C01-F57`<br>`C04-F02` → `C01-F58`<br>`C04-F02` → `C01-F59`<br>`C04-F04` → `C01-F58`<br>`C04-F03` → `C01-F61`<br>`C04-F08` → `C01-F58`<br>`C04-F09` → `C01-F60` |
| C05 | PM01 | C04 | PM01 | PM01 | 1 | `C05-F02` → `C04-F04` |
| C06 | PM00 | C01 | PM00 | PM00 | 9 | `C06-F01` → `C01-F27`<br>`C06-F03` → `C01-F28`<br>`C06-F03` → `C01-F29`<br>`C06-F04` → `C01-F29`<br>`C06-F05` → `C01-F30`<br>`C06-F06` → `C01-F32`<br>`C06-F08` → `C01-F28`<br>`C06-F09` → `C01-F34`<br>`C06-F10` → `C01-F28` |
| C07 | PM01 | C05 | PM01 | PM01 | 7 | `C07-F02` → `C05-F04`<br>`C07-F03` → `C05-F06`<br>`C07-F04` → `C05-F05`<br>`C07-F05` → `C05-F05`<br>`C07-F06` → `C05-F05`<br>`C07-F07` → `C05-F05`<br>`C07-F08` → `C05-F04` |
| C07 | PM01 | C06 | PM00 | PM00 | 1 | `C07-F09` → `C06-F01` |
| C08 | PM07 | C01 | PM00 | PM00 | 5 | `C08-F01` → `C01-F40`<br>`C08-F10` → `C01-F43`<br>`C08-F11` → `C01-F41`<br>`C08-F02` → `C01-F42`<br>`C08-F03` → `C01-F44` |
| C08 | PM07 | C09 | PM02 | PM02 | 1 | `C08-F08` → `C09-F04` |
| C08 | PM07 | C10 | PM02 | PM02 | 7 | `C08-F01` → `C10-F01`<br>`C08-F04` → `C10-F02`<br>`C08-F05` → `C10-F01`<br>`C08-F05` → `C10-F03`<br>`C08-F06` → `C10-F02`<br>`C08-F07` → `C10-F02`<br>`C08-F09` → `C10-F07` |
| C08 | PM07 | C12 | PM02 | PM02 | 1 | `C08-F06` → `C12-F01` |
| C08 | PM07 | C13 | PM02 | PM02 | 1 | `C08-F07` → `C13-F01` |
| C09 | PM02 | C01 | PM00 | PM00 | 12 | `C09-F01` → `C01-F11`<br>`C09-F02` → `C01-F12`<br>`C09-F02` → `C01-F13`<br>`C09-F03` → `C01-F14`<br>`C09-F04` → `C01-F16`<br>`C09-F05` → `C01-F17`<br>`C09-F05` → `C01-F16`<br>`C09-F06` → `C01-F20`<br>`C09-F07` → `C01-F19`<br>`C09-F08` → `C01-F18`<br>`C09-F11` → `C01-F12`<br>`C09-F12` → `C01-F15` |
| C09 | PM02 | C10 | PM02 | PM02 | 3 | `C09-F04` → `C10-F02`<br>`C09-F05` → `C10-F02`<br>`C09-F06` → `C10-F02` |
| C10 | PM02 | C01 | PM00 | PM00 | 9 | `C10-F01` → `C01-F21`<br>`C10-F02` → `C01-F21`<br>`C10-F02` → `C01-F22`<br>`C10-F03` → `C01-F22`<br>`C10-F07` → `C01-F24`<br>`C10-F08` → `C01-F23`<br>`C10-F09` → `C01-F24`<br>`C10-F09` → `C01-F22`<br>`C10-F11` → `C01-F25` |
| C10 | PM02 | C11 | PM02 | PM02 | 2 | `C10-F05` → `C11-F04`<br>`C10-F06` → `C11-F04` |
| C10 | PM02 | C17 | PM02 | PM02 | 2 | `C10-F06` → `C17-F01`<br>`C10-F06` → `C17-F10` |
| C11 | PM02 | C12 | PM02 | PM02 | 2 | `C11-F04` → `C12-F09`<br>`C11-F04` → `C12-F10` |
| C11 | PM02 | C13 | PM02 | PM02 | 7 | `C11-F04` → `C13-F05`<br>`C11-F04` → `C13-F06`<br>`C11-F04` → `C13-F07`<br>`C11-F04` → `C13-F08`<br>`C11-F04` → `C13-F09`<br>`C11-F04` → `C13-F10`<br>`C11-F04` → `C13-F11` |
| C17 | PM02 | C14 | PM02 | PM02 | 10 | `C17-F02` → `C14-F04`<br>`C17-F02` → `C14-F05`<br>`C17-F02` → `C14-F06`<br>`C17-F02` → `C14-F07`<br>`C17-F02` → `C14-F08`<br>`C17-F03` → `C14-F04`<br>`C17-F03` → `C14-F05`<br>`C17-F03` → `C14-F06`<br>`C17-F03` → `C14-F07`<br>`C17-F03` → `C14-F08` |
| C17 | PM02 | C15 | PM02 | PM02 | 6 | `C17-F02` → `C15-F03`<br>`C17-F02` → `C15-F04`<br>`C17-F02` → `C15-F08`<br>`C17-F03` → `C15-F03`<br>`C17-F03` → `C15-F04`<br>`C17-F03` → `C15-F08` |
| C17 | PM02 | C16 | PM02 | PM02 | 8 | `C17-F02` → `C16-F03`<br>`C17-F02` → `C16-F06`<br>`C17-F02` → `C16-F08`<br>`C17-F02` → `C16-F09`<br>`C17-F03` → `C16-F03`<br>`C17-F03` → `C16-F06`<br>`C17-F03` → `C16-F08`<br>`C17-F03` → `C16-F09` |
| C18 | PM03 | C05 | PM01 | PM01 | 4 | `C18-F04` → `C05-F05`<br>`C18-F06` → `C05-F05`<br>`C18-F07` → `C05-F04`<br>`C18-F08` → `C05-F04` |
| C18 | PM03 | C19 | PM03 | PM03 | 1 | `C18-F05` → `C19-F04` |
| C19 | PM03 | C01 | PM00 | PM00 | 2 | `C19-F06` → `C01-F26`<br>`C19-F08` → `C01-F24` |
| C19 | PM03 | C05 | PM01 | PM01 | 2 | `C19-F02` → `C05-F06`<br>`C19-F03` → `C05-F05` |
| C19 | PM03 | C10 | PM02 | PM02 | 4 | `C19-F01` → `C10-F05`<br>`C19-F01` → `C10-F06`<br>`C19-F01` → `C10-F08`<br>`C19-F05` → `C10-F02` |
| C19 | PM03 | C17 | PM02 | PM02 | 1 | `C19-F01` → `C17-F09` |
| C20 | PM05 | C01 | PM00 | PM00 | 5 | `C20-F01` → `C01-F45`<br>`C20-F07` → `C01-F47`<br>`C20-F08` → `C01-F49`<br>`C20-F11` → `C01-F48`<br>`C20-F12` → `C01-F46` |
| C20 | PM05 | C09 | PM02 | PM02 | 1 | `C20-F03` → `C09-F01` |
| C20 | PM05 | C10 | PM02 | PM02 | 4 | `C20-F04` → `C10-F02`<br>`C20-F05` → `C10-F02`<br>`C20-F07` → `C10-F02`<br>`C20-F08` → `C10-F02` |
| C20 | PM05 | C12 | PM02 | PM02 | 2 | `C20-F04` → `C12-F01`<br>`C20-F06` → `C12-F06` |
| C20 | PM05 | C13 | PM02 | PM02 | 1 | `C20-F05` → `C13-F01` |
| C20 | PM05 | C19 | PM03 | PM03 | 1 | `C20-F13` → `C19-F04` |
| C21 | PM05 | C01 | PM00 | PM00 | 7 | `C21-F04` → `C01-F53`<br>`C21-F01` → `C01-F50`<br>`C21-F12` → `C01-F51`<br>`C21-F02` → `C01-F52`<br>`C21-F13` → `C01-F54`<br>`C21-F05` → `C01-F55`<br>`C21-F14` → `C01-F56` |
| C21 | PM05 | C05 | PM01 | PM01 | 7 | `C21-F03` → `C05-F05`<br>`C21-F04` → `C05-F05`<br>`C21-F06` → `C05-F06`<br>`C21-F06` → `C05-F05`<br>`C21-F07` → `C05-F05`<br>`C21-F08` → `C05-F05`<br>`C21-F09` → `C05-F04` |
| C21 | PM05 | C06 | PM00 | PM00 | 1 | `C21-F07` → `C06-F01` |
| C21 | PM05 | C10 | PM02 | PM02 | 1 | `C21-F10` → `C10-F02` |
| C21 | PM05 | C12 | PM02 | PM02 | 1 | `C21-F11` → `C12-F01` |
| C22 | PM04 | C01 | PM00 | PM00 | 3 | `C22-F04` → `C01-F35`<br>`C22-F06` → `C01-F38`<br>`C22-F07` → `C01-F38` |
| C22 | PM04 | C05 | PM01 | PM01 | 1 | `C22-F02` → `C05-F04` |
| C22 | PM04 | C06 | PM00 | PM00 | 1 | `C22-F08` → `C06-F01` |
| C23 | PM04 | C01 | PM00 | PM00 | 3 | `C23-F04` → `C01-F36`<br>`C23-F05` → `C01-F36`<br>`C23-F10` → `C01-F36` |
| C23 | PM04 | C05 | PM01 | PM01 | 3 | `C23-F06` → `C05-F05`<br>`C23-F07` → `C05-F05`<br>`C23-F08` → `C05-F05` |
| C23 | PM04 | C09 | PM02 | PM02 | 1 | `C23-F03` → `C09-F05` |
| C23 | PM04 | C10 | PM02 | PM02 | 4 | `C23-F01` → `C10-F02`<br>`C23-F02` → `C10-F02`<br>`C23-F03` → `C10-F02`<br>`C23-F09` → `C10-F01` |
| C24 | PM07 | C09 | PM02 | PM02 | 1 | `C24-F01` → `C09-F07` |
| C25 | PM06 | C05 | PM01 | PM01 | 11 | `C25-F01` → `C05-F04`<br>`C25-F02` → `C05-F05`<br>`C25-F03` → `C05-F05`<br>`C25-F04` → `C05-F04`<br>`C25-F05` → `C05-F05`<br>`C25-F06` → `C05-F05`<br>`C25-F07` → `C05-F05`<br>`C25-F08` → `C05-F05`<br>`C25-F09` → `C05-F05`<br>`C25-F10` → `C05-F05`<br>`C25-F11` → `C05-F05` |
| C26 | PM06 | C01 | PM00 | PM00 | 1 | `C26-F09` → `C01-F28` |
| C26 | PM06 | C05 | PM01 | PM01 | 2 | `C26-F03` → `C05-F05`<br>`C26-F05` → `C05-F10` |
| C26 | PM06 | C07 | PM01 | PM01 | 1 | `C26-F06` → `C07-F09` |
| C26 | PM06 | C22 | PM04 | PM04 | 1 | `C26-F08` → `C22-F08` |
| C26 | PM06 | C27 | PM06 | PM06 | 2 | `C26-F02` → `C27-F03`<br>`C26-F07` → `C27-F04` |
| C27 | PM06 | C01 | PM00 | PM00 | 2 | `C27-F01` → `C01-F03`<br>`C27-F02` → `C01-F04` |
| C27 | PM06 | C05 | PM01 | PM01 | 4 | `C27-F03` → `C05-F07`<br>`C27-F03` → `C05-F04`<br>`C27-F04` → `C05-F06`<br>`C27-F04` → `C05-F05` |
| C27 | PM06 | C10 | PM02 | PM02 | 2 | `C27-F05` → `C10-F01`<br>`C27-F06` → `C10-F03` |
| C28 | PM07 | C01 | PM00 | PM00 | 1 | `C28-F03` → `C01-F38` |
| C28 | PM07 | C03 | PM01 | PM01 | 2 | `C28-F01` → `C03-F05`<br>`C28-F02` → `C03-F05` |
| C28 | PM07 | C06 | PM00 | PM00 | 2 | `C28-F01` → `C06-F09`<br>`C28-F04` → `C06-F09` |
| N01 | PM01 | N02 | PM00 | PM00 | 1 | `N01-F01` → `N02-F01` |
| N01 | PM01 | N03 | PM00 | PM00 | 3 | `N01-F01` → `N03-F01`<br>`N01-F01` → `N03-F02`<br>`N01-F04` → `N03-F01` |
| N01 | PM01 | N05 | PM04 | PM04 | 2 | `N01-F03` → `N05-F01`<br>`N01-F06` → `N05-F01` |
| N01 | PM01 | N06 | PM04 | PM04 | 1 | `N01-F03` → `N06-F01` |
| N01 | PM01 | N09 | PM05 | PM05 | 1 | `N01-F03` → `N09-F04` |
| N01 | PM01 | N12 | PM04 | PM04 | 1 | `N01-F03` → `N12-F06` |
| N02 | PM00 | N05 | PM04 | PM04 | 1 | `N02-F12` → `N05-F08` |
| N02 | PM00 | N07 | PM03 | PM03 | 2 | `N02-F10` → `N07-F01`<br>`N02-F11` → `N07-F04` |
| N02 | PM00 | N08 | PM03 | PM03 | 8 | `N02-F09` → `N08-F01`<br>`N02-F09` → `N08-F02`<br>`N02-F09` → `N08-F03`<br>`N02-F09` → `N08-F04`<br>`N02-F09` → `N08-F05`<br>`N02-F09` → `N08-F06`<br>`N02-F09` → `N08-F07`<br>`N02-F09` → `N08-F08` |
| N02 | PM00 | N09 | PM05 | PM05 | 2 | `N02-F13` → `N09-F03`<br>`N02-F14` → `N09-F04` |
| N02 | PM00 | N10 | PM04 | PM04 | 1 | `N02-F08` → `N10-F07` |
| N02 | PM00 | N11 | PM06 | PM06 | 5 | `N02-F15` → `N11-F03`<br>`N02-F16` → `N11-F04`<br>`N02-F17` → `N11-F02`<br>`N02-F18` → `N11-F08`<br>`N02-F19` → `N11-F09` |
| N02 | PM00 | N12 | PM04 | PM04 | 4 | `N02-F20` → `N12-F04`<br>`N02-F21` → `N12-F05`<br>`N02-F22` → `N12-F02`<br>`N02-F23` → `N12-F03` |
| N05 | PM04 | N03 | PM00 | PM00 | 4 | `N05-F04` → `N03-F12`<br>`N05-F06` → `N03-F13`<br>`N05-F07` → `N03-F13`<br>`N05-F08` → `N03-F14` |
| N05 | PM04 | N04 | PM03 | PM03 | 2 | `N05-F01` → `N04-F10`<br>`N05-F01` → `N04-F06` |
| N06 | PM04 | N03 | PM00 | PM00 | 2 | `N06-F05` → `N03-F16`<br>`N06-F11` → `N03-F14` |
| N06 | PM04 | N04 | PM03 | PM03 | 3 | `N06-F06` → `N04-F08`<br>`N06-F07` → `N04-F07`<br>`N06-F08` → `N04-F09` |
| N07 | PM03 | N03 | PM00 | PM00 | 6 | `N07-F01` → `N03-F06`<br>`N07-F02` → `N03-F08`<br>`N07-F03` → `N03-F08`<br>`N07-F04` → `N03-F09`<br>`N07-F07` → `N03-F07`<br>`N07-F08` → `N03-F08` |
| N07 | PM03 | N04 | PM03 | PM03 | 5 | `N07-F03` → `N04-F01`<br>`N07-F04` → `N04-F03`<br>`N07-F04` → `N04-F02`<br>`N07-F04` → `N04-F05`<br>`N07-F08` → `N04-F05` |
| N08 | PM03 | N03 | PM00 | PM00 | 2 | `N08-F02` → `N03-F04`<br>`N08-F04` → `N03-F03` |
| N08 | PM03 | N07 | PM03 | PM03 | 2 | `N08-F05` → `N07-F03`<br>`N08-F06` → `N07-F04` |
| N09 | PM05 | N03 | PM00 | PM00 | 2 | `N09-F05` → `N03-F05`<br>`N09-F07` → `N03-F04` |
| N09 | PM05 | N04 | PM03 | PM03 | 1 | `N09-F06` → `N04-F04` |
| N10 | PM04 | N04 | PM03 | PM03 | 1 | `N10-F02` → `N04-F05` |
| N10 | PM04 | N05 | PM04 | PM04 | 1 | `N10-F04` → `N05-F07` |
| N10 | PM04 | N07 | PM03 | PM03 | 1 | `N10-F03` → `N07-F01` |
| N10 | PM04 | N09 | PM05 | PM05 | 1 | `N10-F05` → `N09-F07` |
| N11 | PM06 | N12 | PM04 | PM04 | 8 | `N11-F01` → `N12-F01`<br>`N11-F02` → `N12-F01`<br>`N11-F04` → `N12-F01`<br>`N11-F05` → `N12-F01`<br>`N11-F06` → `N12-F01`<br>`N11-F07` → `N12-F01`<br>`N11-F08` → `N12-F01`<br>`N11-F09` → `N12-F01` |
| N12 | PM04 | N03 | PM00 | PM00 | 6 | `N12-F01` → `N03-F18`<br>`N12-F02` → `N03-F19`<br>`N12-F03` → `N03-F20`<br>`N12-F04` → `N03-F21`<br>`N12-F05` → `N03-F22`<br>`N12-F06` → `N03-F19` |

# 3. Critical workflow call sequences

## WF-01 Controller startup

**Ownership:** PM00 owns bootstrap and registration; PM04 supplies polling interface.

```text
C00-F01 LoadControllerConfig
  → C00-F02 OpenControllerDB
  → C00-F03 RunControllerMigrations
  → C00-F04 BuildController
  → C00-F05 StartController
  → C02-F01 BuildRouter
  → C22-F01 ScheduleNodePolling
```

## WF-02 Create/edit/Push node config

**Ownership:** PM02 owns Draft/IR/Compiler contracts; PM03 owns deployment and node apply. Cross-PM boundary is immutable Revision + Bundle.

```text
C10-F01 GetOrCreateDraft
  → C10-F02 PatchDraft
  → C10-F05 ValidateDraft
  → C11-F04 BuildNodeIR
  → C17-F01 CompileNode
  → C10-F08 CreateRevision
  → C17-F09 BuildDeploymentBundle
  → C19-F01 PrepareDeployment
  → C19-F02 UploadDeployment
  → C19-F03 ApplyDeployment
  → N08-F01 InspectBundle
  → N08-F04 ApplyPolicyDocument
  → N08-F05 StageBundleToSlot
  → N08-F06 SwitchIfRequested
  → C19-F06 FinalizeDeployment
```

## WF-03 Clone configuration to another node

**Ownership:** PM07 owns copy UX; PM02 owns Draft semantics; PM03 owns Push.

```text
C08-F05 CloneFullNodeDraft
  → C10-F01 GetOrCreateDraft
  → C10-F03 ReplaceDraft
  → C08-F09 PreviewCopyDiff
  → C10-F05 ValidateDraft
  → C19-F04 PushNodeConfig
```

## WF-04 One-click bootstrap

**Ownership:** PM01 owns bootstrap lane; PM00 provides node state/IPC contracts; PM03 provides slot contract.

```text
C07-F09 RunOneClickBootstrap
  → C07-F01 BuildBootstrapPlan
  → C07-F02 ProbeBootstrapEnvironment
  → C07-F03 UploadNodeBinaries
  → C07-F04 InstallNodeLayout
  → N00-F01 InitNode
  → C07-F05 InstallNodeSystemd
  → C07-F06 InitializeNodeState
  → C07-F07 InstallInitialSlots
  → C07-F08 VerifyBootstrap
```

## WF-05 Node-local traffic and quota

**Ownership:** PM04 owns the full autonomous loop; PM03 provides frozen XrayRuntime interface.

```text
N01-F03 StartSchedulers
  → N05-F01 CollectTrafficOnce
  → N04-F06 QueryStats
  → N05-F02 ParseXrayStatName
  → N05-F03 ComputeDelta
  → N05-F04 ApplyCounterDelta
  → N06-F01 EvaluateAllPolicies
  → N06-F05 ApplyEnforcementPlan
  → N06-F06 DisableVLESSClient
  → N06-F08 ApplyHysteriaClientChanges
```

## WF-06 Manual traffic reset

**Ownership:** PM04 owns reset semantics; PM01 only transports the command; PM00 owns IPC envelope.

```text
C23-F06 ResetNodeTraffic
  → C05-F05 RunStream
  → N02-F03 HandleCommand
  → N05-F08 ResetScope
  → N06-F11 ProcessScheduledResets
```

## WF-07 Stage and switch A/B Slot

**Ownership:** PM03 owns the complete state machine; Workers may implement leaf functions but PM integrates the sequence.

```text
C18-F03 CreateSlotPlan
  → C19-F01 PrepareDeployment
  → N08-F05 StageBundleToSlot
  → N07-F03 StageConfig
  → N04-F01 TestConfig
  → C18-F06 SwitchActiveSlot
  → N07-F04 ActivateSlot
  → N04-F03 StopActive
  → N04-F02 StartSlot
  → N04-F05 GetRuntimeStatus
```

## WF-08 Create encrypted relay

**Ownership:** PM05 owns relay composition; PM02 owns Inbound/Outbound/Draft interfaces; PM03 owns deployment.

```text
C20-F01 CreateRelayLink
  → C20-F02 BuildRelayPreset
  → C20-F03 GenerateRelayServiceIdentity
  → C20-F04 ConfigureLandingInbound
  → C12-F01 CreateInbound
  → C20-F05 ConfigureSourceOutbound
  → C13-F01 CreateOutbound
  → C20-F06 BindSourceInbounds
  → C12-F06 SetInboundOutbound
  → C20-F09 ValidateRelayEncryption
  → C20-F10 PreviewRelayDeployOrder
  → C19-F04 PushNodeConfig
```

## WF-09 Certificate policy and autonomous renewal

**Ownership:** PM05 owns certificate policy and node renewal; PM01 owns SSH transport; PM03 owns Xray restart interface.

```text
C21-F05 CreateCertificateProfile
  → C21-F06 PushCertificatePolicy
  → C05-F06 Upload
  → C05-F05 RunStream
  → N09-F02 ApplyCertificatePolicy
  → N09-F04 RenewDueCertificates
  → N09-F03 IssueCertificate
  → N09-F05 InstallCertificateFiles
  → N09-F06 ReloadXrayAfterRenew
```

## WF-10 Poll and display node status

**Ownership:** PM04 owns snapshot contract; PM07 consumes dashboard API; PM01 owns transport.

```text
C22-F02 PollNode
  → C05-F04 Run
  → N10-F06 BuildNodeSnapshot
  → N10-F07 PrintSnapshotJSON
  → C22-F03 ParseNodeSnapshot
  → C22-F04 StoreNodeSnapshot
  → C28-F02 GetNodeCards
  → C29-F03 NodeOverviewTab
```

## WF-11 System/kernel update

**Ownership:** PM06 owns operation semantics; PM01 provides SSH transport; PM00 task engine records progress.

```text
C25-F04 ListAvailableKernels
  → C25-F05 InstallKernel
  → C05-F05 RunStream
  → N11-F03 ListKernels
  → N11-F04 InstallKernel
  → N11-F05 SetDefaultKernel
  → N11-F08 Reboot
```

## WF-12 DD/reinstall and restore

**Ownership:** PM06 owns DD state machine; PM01 owns rebootstrap; PM03 owns configuration restoration; explicit user irreversible gate required.

```text
C26-F01 CreateDDPlan
  → C26-F02 CapturePreDDState
  → C27-F03 BackupNode
  → C26-F03 UploadOrInvokeDDScript
  → C26-F05 PollSSHAfterDD
  → C26-F06 RebootstrapAfterDD
  → C07-F09 RunOneClickBootstrap
  → C26-F07 RestoreNodeState
  → C27-F04 RestoreNode
  → C26-F08 FinalizeDD
```


# 4. Transaction and failure boundaries

- Controller database transactions never span SSH calls.
- Draft/Revision creation completes before Bundle upload.
- Node policy and Slot staging are separate local transactions; N08 owns their apply order.
- Xray statistics collection failure does not reset local counters.
- Certificate failure does not stop traffic/quota schedulers.
- Slot activation failure returns to the previously active Slot.
- A Worker may not move any of these boundaries; the owning PM must revise the contract.

# 5. Dependency-cycle rule

The module dependency graph must remain acyclic. Callback/event injection may be used at composition time to avoid package cycles, but ownership and event contract remain PM-defined.

# 6. Cross-PM compatibility tests

| Contract | Provider PM | Consumer PMs | Required test |
|---|---|---|---|
| Repository interfaces and migrations | PM00 | all Controller PMs | repository fake + SQLite migration smoke |
| Task/event/artifact interface | PM00 | PM01–PM07 | handler registration and event replay |
| SSHExecutor/SFTP interface | PM01 | PM03–PM06 | fake SSH command/stream/transfer contract |
| Draft/IR/CompiledRevision/Bundle | PM02 | PM03, PM05, PM07 | golden compile + bundle schema round-trip |
| XrayRuntime/Slot/Deploy commands | PM03 | PM04, PM05, PM06 | fake runtime + node IPC contract |
| Snapshot/Traffic/Quota schema | PM04 | PM07, PM06 backup | JSON/SQLite round-trip and reset behavior |
| Relay/Certificate models | PM05 | PM02, PM07 | preset compile and node policy round-trip |
| SystemOps/DD state package | PM06 | PM01, PM03, PM04 | backup/restore contract with fake node |
| UI API DTOs | provider PMs | PM07 | generated/checked TypeScript schemas and mocked API tests |
