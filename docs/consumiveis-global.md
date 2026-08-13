# Consumíveis do WYD Go

Catálogo baseado nos itens do Global que possuem `EF_38` (`EF_VOLATILE`).

O valor de `EF_38` define o tipo de uso. O servidor deve consumir o item somente
quando a regra correspondente estiver implementada; valores desconhecidos devem
ser rejeitados e sincronizados novamente no cliente.

## Regras por tipo

| EF_38 | Tipo | Efeito |
|---:|---|---|
| 1 | Poção HP/MP | Recupera HP ou MP conforme `EF_4`/`EF_5`. |
| 2 | Moeda | Converte o item em Gold. |
| 3 | Chave/emblema | Abre a porta, evento ou conteúdo correspondente. |
| 4 | Poeira de Ori | Refina o item selecionado. |
| 5 | Poeira de Lac | Refina o item selecionado. |
| 7 | Poeira de Fada | Aumenta o nível da Fada. |
| 9 | Minério | Entra no fluxo de combinação/refino. |
| 10 | Kappa | Aplica buff Kappa temporário. |
| 11 | Retorno | Teleporta para a cidade salva. |
| 12 | Gema Estelar | Salva a posição de retorno. |
| 13 | Portal | Teleporta para a posição salva. |
| 15 | Ração | Alimenta a montaria. |
| 16 | Essência de montaria | Reanima/afeta a montaria correspondente. |
| 18 | Envelope | Entrega a recompensa definida pelo evento. |
| 19 | Fogos | Executa o efeito visual/evento. |
| 20 | Carta de duelo | Inicia o fluxo de duelo. |
| 21–30 | Pergaminho de água | Executa o estágio correspondente da quest. |
| 32 | Livro/skill ou Joia PvP | Aprende skill ou aplica joia conforme o item. |
| 41–48 | Contrato | Invoca o mercenário correspondente. |
| 51 | Entrada | Inicia entrada/evento correspondente. |
| 52 | Combate | Aplica buff de combate. |
| 53 | Mental | Aplica buff mental. |
| 54–57 | Buff especial | Aplica o buff definido pelo item. |
| 58 | Vigor | Aumenta HP/MP temporariamente. |
| 60–63 | Comida | Aplica recuperação ou buff de comida. |
| 64–66 | Divina | Aplica a Poção Go/Divina pelo prazo do item. |
| 70–77 | Transformação | Transforma o personagem. |
| 89 | Remoção | Remove transformação/estado correspondente. |
| 90–94 | Crescimento/recuperação | Altera crescimento ou vida da montaria. |
| 131–140 | Pergaminho normal | Executa o estágio da quest normal. |
| 161–170 | Pergaminho arcano | Executa o estágio da quest arcana. |
| 171–179 | Convite/mapa/evento | Abre o conteúdo correspondente. |
| 180–183 | Gema base | Aplica Diamond, Emerald, Coral ou Garnet. |
| 184–186 | Gold/visual | Converte Gold ou aplica cor/visual. |
| 188–194 | Quest/evento | Consome e executa a etapa correspondente. |
| 195–198 | Scroll/serviço | Executa caça, aceleração ou serviço. |
| 200–205 | Buff/especial | Aplica buff prolongado ou efeito especial. |
| 230 | Coragem | Aplica o Remédio da Coragem. |
| 235 | Minério antigo | Aplica o adicional antigo correspondente. |
| 240–244 | Especial | Executa desbloqueio, joia, scroll ou evento. |

## Itens especiais implementados por ID

| ID | Nome | Efeito |
|---:|---|---|
| 4139 | Baú de Experiência | Adiciona tempo ao buff de experiência. |
| 4140 | Baú de Experiência | Adiciona tempo ao buff de experiência. |
| 4144 | Baú de Experiência | Adiciona tempo ao buff de experiência. |
| 3314 | Frango Assado | Aplica recuperação/buff de comida. |
| 3361 | Poção Sephira 7 dias | Buff Sephira por 7 dias. |
| 3362 | Poção Sephira 15 dias | Buff Sephira por 15 dias. |
| 3363 | Poção Sephira 30 dias | Buff Sephira por 30 dias. |
| 3379 | Poção Go 7 dias | HP +30%, MP +20%, dano +20%, joias PvP e proteção da montaria. |
| 3380 | Poção Go 15 dias | HP +30%, MP +20%, dano +20%, joias PvP e proteção da montaria. |
| 3381 | Poção Go 30 dias | HP +30%, MP +20%, dano +20%, joias PvP e proteção da montaria. |

## Fonte e validação

- Fonte dos IDs: `WYD Global/Global_ItemList_Numeric.csv`.
- Fonte do comportamento: `tmserver/internal/handler/item.go`.
- Catálogo de regras: `tmserver/internal/handler/consumible.go`.
- O catálogo completo deve ser regenerado quando o `ItemList` Global mudar.
- `/nobuff` limpa os buffs antes de cada teste.

