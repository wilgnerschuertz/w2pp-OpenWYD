# Inventário de mapas do cliente

Origem: `C:\\Users\\Wilgner\\Documents\\Source Client\\v769ClientRelease\\Env`.

## Recursos encontrados

- 110 `Field*.dat`: dados de objetos e configuração do campo.
- 112 `Field*.trn`: terreno carregado pelo cliente.
- 4 `Field*.map`: recursos especiais (`0815`, `0816`, `0915`, `0916`).
- 305 arquivos `.wys`: tiles/recursos visuais do terreno.
- `AttributeMap.dat`: mapa de atributos e colisões.

O cliente calcula o campo pela fórmula `Field%02d%02d`, usando `HomeTownX >> 7` e
`HomeTownY >> 7`. Portanto, `Field1615` corresponde ao bloco iniciado em
`(16*128, 15*128)`.

## Coordenadas para teste

As coordenadas abaixo são os centros das regiões definidas em
`Release/TMsrv/run/Regions.txt` e podem ser usadas por um administrador com
`/teleport x,y`.

| Região | Coordenada |
|---|---:|
| Guerra de Cidades | `191,190` |
| Monster City | `320,320` |
| RvR | `1151,2049` |
| Pesadelo N/M/A | `1308,317` / `1092,321` / `1222,177` |
| Deserto Pilar/Manticora/Lugefer | `1209,1727` / `1339,1724` / `1340,1849` |
| Deserto Baixo/Reino | `1459,1728` / `1595,1731` |
| Reino Red/Zona Neutra/Reino Blue | `1727,1591` / `1727,1726` / `1799,1864` |
| Azran Reino/Jardim | `1986,1661` / `2307,1660` |
| Castelo Zakun/Azran Zakun | `2242,1226` / `2237,1413` |
| Coliseu/Azran Torre | `2635,1728` / `2498,1794` |
| Erion | `2559,2041` |
| Campo de Treino | `2110,1993` |
| Armia | `2424,2112` |
| Entrada Dungeon | `2370,2233` |
| Karden | `3709,2952` |
| Água N/M/A | `1085,3517` / `1214,3645` / `1343,3518` |
| Portão Infernal | `1789,3650` |
| Vale Escondido | `2240,3647` |
| Submundo 1/2 | `1410,3776` / `1343,4027` |
| Cubo N/M/A | `1726,4030` / `1852,3904` / `1984,4032` |
| Kefra esquerda/meio/direita | `2241,3970` / `2369,3970` / `2493,3971` |
| Lan N/M/A | `3643,3644` / `3775,3520` / `3914,3651` |
| Cassino | `4034,4034` |
| Pistas | `3466,1342` |
| Kefra City | `3260,1726` |
| Big Cubo | `1337,1479` |
| Nova Guerra Noatun | `1020,1471` |

## Mapas especiais

- Duelo 1×1: área `142,4007` até `195,4082`.
- Spawn do desafiante: `147,4044`.
- Spawn do oponente: `189,4044`.
- Saída do duelo: `2572,1752`.
- Pistas `+0` a `+6`: ficam dentro da área ampla `3330,1025` até
  `3602,1659`, composta pelos campos `Field2608` até `Field2711`.
- Pontos conhecidos da Pista: `3358,1582` (Pista +2) e `3390,1439`
  (Amon da Pista +2).

Os mapas de Pista são um conjunto de salas dentro da mesma região de campos,
não sete arquivos `Field` isolados. Os graus `+0` a `+6` são diferenciados
principalmente pela geometria/rotas e pelos geradores de monstros.

## Observação

Algumas regiões aparecem mais de uma vez no arquivo por terem áreas contíguas
ou regras diferentes. A coordenada é um ponto central aproximado; o servidor
deve validar se o destino é caminhável antes de teleportar.
