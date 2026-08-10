# Paridade DB/TM: Prime 7.69 para Go + PostgreSQL

## Decisão arquitetural

O PostgreSQL é a fonte de verdade da nova stack. O material Prime 7.69 é uma
referência de comportamento, conteúdo e formatos legados; os seus formatos de
persistência não devem voltar a ser a autoridade da aplicação Go.

Esta decisão mantém o contrato do cliente WYD (`STRUCT_MOB` e os arquivos de
conteúdo) sem reintroduzir as limitações do save binário por conta.

## Evidência coletada no pacote Prime

| Origem | Formato | Uso observado | Autoridade na migração |
| --- | --- | --- | --- |
| `DBSrv/run/account/<letra>/<conta>` | binário por conta | save do jogador; a amostra `admin` tem 8.792 bytes | importar somente após decodificar esta variante |
| `DBSrv/run/DB/WYD.db` | SQLite | modelo de editor/administração; todas as tabelas da cópia estão vazias | referência de campos, nunca fonte de dados do jogo |
| `DBSrv/run/Config/baseMob.json` | JSON | quatro templates iniciais: TK, FM, BM e HT | referência para a criação de personagem |
| `TMSrv/run/npc/<nome>` | `STRUCT_MOB`, 816 bytes | template bruto de NPC/monstro | continua como conteúdo compatível com o cliente |
| `TMSrv/run/NPCGener.txt` | texto | spawns, grupos, rotas e temporizadores | importar para PostgreSQL quando a edição de spawns for habilitada |
| `TMSrv/run/SaveBuff/<personagem>.json` | JSON | `BOXEXP`, `PVM`, `SAUDE`, `SEPHIRA` | modelar como estado de personagem após validar cada regra de jogo |

O `WYD.db` contém tabelas `account`, `character`, `character_score`,
`character_bag`, `item`, `item_effect`, `mob`, `mob_bag`,
`mob_generator_list` e `mob_generator_actions`. Como a cópia não possui linhas,
ela não prova um fluxo de produção e não substitui os arquivos de conta.

## Mapa de dados

| Conceito Prime | PostgreSQL/Go atual | Situação |
| --- | --- | --- |
| conta, bloqueio e saldo | `account` | migrado; senhas/PINs usam Argon2id, nunca texto puro |
| quatro personagens por conta | `character(account_id, slot)` | migrado com unicidade por slot |
| score, HP/MP, atributos, dano, defesa, crítico e resistências | `character` | migrado e salvo no autosave/equipamento |
| equipamento, inventário e baú | `item` | migrado e transacional |
| buffs persistentes | `affect` | migrado; Divine tem tratamento específico |
| skills, masteries e barras | `character` + `skill_definition` | migrado |
| templates de mobs | `mob_template_stat` + `mob_template_equip` sobre `npc/<nome>` | atributos no banco; bytes de protocolo preservados no conteúdo |
| drops e IA | `mob_drop_rule` e `mob_behavior_rule` | migrado, com publicação de regras |
| grupos, rotas e pontos de spawn | `NPCGener.txt` em disco | pendente de normalização no PostgreSQL |
| `BOXEXP`, `PVM`, `SAUDE`, `SEPHIRA` | inexistente | pendente de semântica e migração |

## Ordem segura de implementação

1. Criar testes de paridade para cada campo persistido antes de ampliar o
   esquema.
2. Decodificar o arquivo Prime de 8.792 bytes com amostras controladas; não
   reutilizar o parser de 7.952 bytes sem validação por offsets.
3. Modelar os quatro campos de `SaveBuff` com nomes de domínio, limites e
   momentos de atualização conhecidos.
4. Normalizar geradores, rotas e spawns do `NPCGener.txt` em tabelas próprias;
   publicar alterações para a TM sem violar o loop único do mundo.
5. Criar importadores idempotentes para dados Prime. Arquivos legados ficam
   somente como entrada de migração, nunca como escrita concorrente da TM.

## Regras de segurança e operação

- Toda alteração de schema usa uma migration PostgreSQL com `up` e `down`.
- Cada etapa é um commit próprio, com título, descrição da equivalência
  Prime → Go/PostgreSQL e testes executados.
- A TM continua a ser a única dona do estado vivo; I/O de PostgreSQL permanece
  assíncrono e retorna ao loop do mundo.
- Nenhuma senha, `BlockPass`, HWID/TempKey ou identificador pessoal legado é
  migrado como texto puro.
