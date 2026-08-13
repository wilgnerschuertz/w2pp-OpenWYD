# Auditoria do personagem: referência 7.69 e PostgreSQL

Data: 2026-08-13.

Fontes primárias consultadas:

- `C:\Users\Wilgner\Documents\Source Client\Servidor\Source\Code\Common\Basedef.h` (`STRUCT_MOBExtra`);
- `...\TMSrv\_MSG_Use_Item.cpp` (NT, Pesadelo, Escritura e Elixir de Kersef);
- `...\TMSrv\GetFunc.cpp` e `NTask_Quests.cpp` (portal Kefra e KefraTicket);
- schema PostgreSQL e `internal/store/store_live.go` desta base.

## Regra de modelagem

`character` deve conter o estado permanente, de valor único e diretamente pertencente ao personagem. Estados repetíveis ou de vida própria ficam normalizados:

- equipamentos/inventário: `item`;
- buffs: `affect`;
- uma instância de quest cronometrada: `character_quest_runtime`;
- PvP agregado: `character_pvp_stats`;
- estado auxiliar de consumíveis: `character_aux_state`.

Campos `coin`/`cargo_coin` não são saldo independente. São espelhos de 32 bits para o cliente legado; `character.gold` e `account.cargo_gold` são as fontes autoritativas até 999.999.999.999.

## Campos já presentes em `character`

| Grupo | Situação |
|---|---|
| identidade, slot, classe visual e de skills | presente |
| nível, EXP, atributos, pontos, HP/MP, AC/dano, resistências | presente |
| gold estendido e espelho `coin` | presente; precisa normalização automática |
| posição de Gema, cidade, clã, guilda, cidadania, fama, alma | presente |
| skills, barras e especializações | presente |
| PKPoint, Guilty, CurKill, TotKill | presente |
| Celestial Lv40/Lv90, Circle/Arcana e Terra Mística | presente parcialmente |
| equipamento/inventário, itens temporários e affects | presentes nas tabelas próprias |

## Campos permanentes ainda ausentes

| Coluna proposta | Tipo | Evidência/uso legado | Destino |
|---|---:|---|---|
| `mortal_face` | smallint | modelo-base do personagem e transformação Arch/Celestial | `character` |
| `mortal_newbie_quest` | smallint | etapas do Campo de Treino | `character` |
| `mortal_molar_gargula` | smallint | quest Molar de Gárgula | `character` |
| `mortal_pilula_orc` | smallint | quest/uso da Pílula Orc | `character` |
| `mortal_training` | smallint | flag de treino legado | `character` |
| `arch_mortal_slot` | smallint | vínculo do Arch ao Mortal de origem | `character` |
| `arch_mortal_level` | smallint | nível do Mortal usado nos cálculos de evolução | `character` |
| `arch_level_355` | boolean | gate da evolução Arch 355 | `character` |
| `arch_level_370` | boolean | gate da evolução Arch 370 | `character` |
| `arch_cristal_quest` | smallint | progresso dos quatro cristais | `character` |
| `celestial_arch_level` | smallint | nível do Arch usado na criação/score do Celestial | `character` |
| `celestial_original_level` | smallint | nível do Celestial salvo em transformação | `character` |
| `subcelestial_original_level` | smallint | nível do SubCelestial salvo em transformação | `character` |
| `subcelestial_bonus_120` | boolean | prêmio único Lv120 | `character` |
| `subcelestial_bonus_150` | boolean | prêmio único Lv150 | `character` |
| `subcelestial_bonus_180` | boolean | prêmio único Lv180 | `character` |
| `subcelestial_bonus_200` | boolean | prêmio único Lv200 | `character` |
| `celestial_reset_count` | smallint | até três resets pós-Arcana | `character` |
| `nightmare_tickets` | integer | **NT**: saldo de entradas de Pesadelo para Celestial/Sub | `character` |
| `nightmare_ticket_issued_at` | timestamptz | **LastNT**: Escritura concede +13 e possui cooldown de 72h | `character` |
| `kefra_tickets` | integer | **KT/KefraTicket**: entrada Kefra → Hall, consumida no portal; quest concede +100 | `character` |
| `last_guild_penalty_at` | timestamptz | **LastPenalty**: cooldown de 24h após penalidade/saída de guilda | `character` |
| `kersef_bonus_seconds` | integer | **CheckTimeKersef**: Elixir de Kersef acumula 300/600/900 s | `character` |
| `held_exp` | bigint | **Hold**: EXP temporariamente retida/pendente | `character` |
| `daily_exp` | bigint | **DayLog.Exp**: EXP acumulada no dia | `character` |
| `daily_exp_day` | smallint | **DayLog.YearDay**: dia do ano que identifica o acumulador | `character` |
| `donate_last_at` | timestamptz | **DonateInfo.LastTime**, se o sistema legado de doação por personagem for mantido | `character` |
| `donate_count` | integer | **DonateInfo.Count**, idem | `character` |
| `revision` | bigint | versão monotônica para detectar edição externa segura | `character` |
| `updated_at` | timestamptz | auditoria e publicação de mudança | `character` |

## Estado que não deve virar coluna simples de `character`

| Estado legado | Modelo PostgreSQL correto |
|---|---|
| `SaveCelestial[2]` (snapshot completo para trocar Mortal/Arch/Celestial) | nova tabela `character_transformation_snapshot`, uma linha por personagem e forma salva |
| inventário/equipamento/cargo | `item` com instância individual |
| buffs e debuffs | `affect` |
| quest temporizada em andamento | `character_quest_runtime` |
| contadores diários de recompensa | tabelas `daily_reward_*` por conta; não duplicar |
| sessão, party, trade, alvo, rota, posição atual | memória da TM; persistir somente quando existir regra de reconexão |

## NT e KT confirmados

### NT — entradas do Pesadelo

`STRUCT_MOBExtra.NT` é um contador por personagem. A Escritura do Pesadelo (`Vol == 212`) registra `LastNT` e adiciona `13` entradas; há bloqueio de 72 horas. Ao iniciar Pesadelo A, cada Celestial/SubCelestial participante precisa de NT e consome uma entrada. Portanto a modelagem correta é `nightmare_tickets` + `nightmare_ticket_issued_at`, nunca uma flag booleana.

### KT — Ticket de Kefra

Na fonte o nome é `KefraTicket`. O portal em `(2364,3892)` só permite Kefra → Hall quando `KefraTicket > 0` e decrementa uma unidade. A quest `NTask_Sobrevivente` concede `+100`. Portanto “KT” deve ser a coluna `kefra_tickets` por personagem. Não há evidência de que seja Vale Escondido.

## Lacunas funcionais atuais

Mesmo para campos já existentes, ainda há lacunas a equalizar:

1. `CharacterState`, `CharacterSave`, domínio, protobuf e SQL não carregam/salvam os campos da matriz ausente.
2. A TM ainda não implementa Pesadelo/Kefra completos, portanto NT/KT devem ser persistidos primeiro e consumidos somente quando os fluxos forem portados.
3. `Circle` já existe, mas a fonte possui também `Celestial.Arcana`; é preciso preservar ambos até confirmar se a versão 7.69 os trata como equivalentes.
4. `character_aux_state` (`box_exp`, `pvm`, `health`, `sephira`) precisa de documentação de efeito e não deve receber NT/KT.
5. Não existe versão/revisão em `account` e `character`; sem isso uma edição externa pode concorrer com o autosave.

## Ordem de implementação recomendada

1. Migration aditiva com as colunas acima, `updated_at` e `revision`; sem remoção de dados.
2. Propagar os campos por domínio, store, gRPC, `CharacterState` e `CharacterSave`.
3. Criar `character_transformation_snapshot` para `SaveCelestial[2]`.
4. Regras de recarga: publicação de personagem online baseada em `revision`, preservando inventário/afects que continuam autoritativos no loop.
5. Portar e testar Pesadelo, Escritura, portal Kefra/Hall, elixir de Kersef e gates de evolução usando as novas colunas.
