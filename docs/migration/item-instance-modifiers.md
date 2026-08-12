# Modificadores por instância de item

## Objetivo

`STRUCT_ITEM` continua sendo a camada legada de compatibilidade: índice, refino,
gema e seus três pares de efeitos. As regras novas pertencem à instância do item,
nunca ao slot que ela ocupa.

## Fonte de verdade

`item.instance_id` é a identidade estável do registro persistido.
`item_modifier` contém uma linha por adicional, sem limite de quantidade.

| Campo | Regra |
|---|---|
| `modifier_key` | identificador estável, por exemplo `damage_flat`, `critical_flat`, `damage_pvp` |
| `value` | `BIGINT`, portanto suporta de 1 até 65.000 e além |
| `value_mode` | `flat`, `percent` ou `multiplier` |
| `source` | origem auditável: `base`, `refine`, `gem`, `legionario`, `event`, `rng` |
| `expires_at` | opcional para bônus temporário |

## Migração gradual

1. A TM calcula modificadores dessa tabela; o cliente apenas os exibe.
2. Legionário é o primeiro adicional migrado. `le_modifier` permanece por uma
   versão como espelho de compatibilidade.
3. Dano, crítico, defesa e ataque mágico serão migrados um por vez, com testes
   de paridade antes de desativar sua leitura legada.

Esse desenho permite múltiplos adicionais por item e mantém refino, gemas e os
efeitos históricos intactos durante toda a transição.
