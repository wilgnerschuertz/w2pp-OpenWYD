# NPCs das cidades — referência histórica da era Ongame

> Levantamento inicial em 11-08-2026. Este documento separa a documentação
> histórica dos dados que existem no conteúdo local. Ele não deve, sozinho,
> criar ou remover NPCs do banco.

## Como ler a lista

- **Histórico**: nome e função registrados em guias preservados da época.
- **Local**: o NPC/posição existe no conteúdo ou no seed atual deste projeto;
  isso confirma o dado técnico, mas não prova que aquela versão era a da
  Ongame.
- Onde não há coordenada publicada, ela fica como `—`: não devemos inventar
  uma posição por aproximação.

As cidades escritas como "Notaun" em alguns guias são **Noatun**.

## Armia

| NPC | Função histórica | Evidência local |
|---|---|---|
| Martin / Aki | cura, pergaminhos e suprimentos | Aki: 2144,2088 |
| Fore Learner | habilidades de Huntress | presente no seed |
| Cap. Cavaleiros | habilidades de TransKnight | presente no seed |
| Mestre Archi | habilidades de BeastMaster | 2077,2123 |
| Ancião Foema | habilidades de Foema | presente no seed |
| Ferreiro / Smith | armaduras básicas FM/TK | 2145,2115 |
| Arnod | armaduras básicas HT/BM | 2075,2120 |
| Galford | armas | 2078,2099 |
| Guarda de Carga | depósito | presente no seed |
| Mestre Grifo | teleporte para dungeons/quests | presente no conteúdo bruto; validar spawn no banco |
| Treinador-chefe / Kibita | treinamento inicial / cidadania | presente no conteúdo bruto |
| Balmus | desafiante de guerra de guilda | presente no conteúdo bruto |
| Nell | loja premium | presente no conteúdo bruto |
| Dragão Dourado | opção de arma / tesouro | presente no conteúdo bruto |

## Erion

| NPC | Função histórica | Evidência local |
|---|---|---|
| Parche | cura, pergaminhos e comida | 2470,2008 |
| Reiners | armas | 2468,1996 |
| Neptus | armaduras FM | 2467,1999 |
| Reimers | armaduras BM | 2468,1996 |
| Rophelion | armaduras TK | 2468,2002 |
| Lubien / Luvian | armaduras HT | 2470,1993 |
| Capturador de Montaria | alimentar montaria | presente no seed |
| Mestre de Montaria | ressurreição/montarias | presente no conteúdo bruto |
| Guarda de Carga | depósito | presente no seed |
| Empis | desafiante de guerra de guilda | presente no conteúdo bruto |
| Nell | loja premium | presente no conteúdo bruto |

## Azran

| NPC | Função histórica | Evidência local |
|---|---|---|
| Ruti | cura e pergaminhos | 2486,1702 |
| Lucy | cura, pergaminhos e suprimentos | 2550,1716 |
| Tera / Guarda de Carga | depósito | 2476,1688 e 2595,1725 |
| Ferreiro / Smith | armaduras TK | presente no seed |
| Rapein | armaduras FM | presente no seed |
| Lainy | armaduras HT | presente no conteúdo bruto |
| Arnod | armaduras BM | presente no conteúdo bruto |
| Arnold | armas | presente no conteúdo bruto |
| Jeffi | círculos de formulação / pós Ori e Lac | presente no conteúdo bruto |
| Shaman | reset de habilidades e maestria | presente no conteúdo bruto |
| Kara | desafiante de guerra de guilda | presente no conteúdo bruto |
| Ailine | evolução +9 → +10 | presente no conteúdo bruto |
| Akata | armaduras God | presente no conteúdo bruto |
| Dragão Prateado Grewpain | serviço especial de armas | presente no conteúdo bruto |
| Combinador Ancient | criação de Ancient +9 | coordenada comunitária aproximada: 2530,1733 |
| Nell | loja premium | presente no conteúdo bruto |

## Noatun, Gelo e Kefra

Para estas cidades a pesquisa histórica localizada até agora é incompleta. Abaixo
está apenas o que pode ser citado sem transformar suposição em regra de jogo.

| Mapa | NPC | Função | Evidência local |
|---|---|---|---|
| Noatun | GodGovernment | troca de pontos PvP por fama | histórico preservado |
| Noatun | Lindy | liberações de Arch 355/370 | histórico preservado |
| Noatun | Angela | depósito | 1048,1744 |
| Noatun | Pescador, Cap. Rowena, Perzen, Berlund, Hestia, Torcedor, Merc. Fantasma | função a confirmar antes de catalogar | spawns atuais 1053–1073,1715–1739 |
| Gelo (Nifleheim) | Guarda de Carga | depósito | 3660,3135 |
| Gelo (Nifleheim) | Repus | Arena Real | referência posterior: 3666,3138 |
| Kefra | Guarda de Carga | depósito | 3241,1683 |
| Kefra | Creta | função a confirmar | 3266,1708 |

## Fontes

1. [WYD Global — Towns and NPCs inside town (2011)](https://wydislove.blogspot.com/2011/07/towns-and-npcs-inside-town.html): relação histórica de funções em Armia, Erion e Azran.
2. [WYD Spawn — post preservado de 2010](https://wyd-spawn.blogspot.com/2010/06/): GodGovernment e Lindy em Noatun.
3. [Guia do WYD — Jardineiro (2009)](https://guiadowyd.blogspot.com/2009/): referência de período para quests/cidades.
4. [WYD Old Guard — criação de Ancient](https://wydoldguard.com.br/guia/criacao-de-arma-ancient/): corrobora o Combinador Ancient em Azran.
5. `Release/TMsrv/run/NPCGener.txt`, `internal/migrations/0006_default_npc_seed.up.sql` e o banco local: confirmação técnica dos templates e/ou posições atuais.

## Próximo passo seguro

Antes de importar NPCs faltantes, montar uma planilha de decisão por cidade com
**template**, **merchant/handler**, **coordenada exata**, **diálogo**, **loja** e
**fonte**. Assim não colocamos um NPC visual no mapa sem a função correspondente
no TM/DB.

## Aplicação no servidor

Armia e Erion já possuíam seus blocos clássicos no banco. A migration
`0048_restore_original_azran_npcs` restaura os dez blocos originais de Azran
que faltavam no roster gerenciado — inclusive as cinco lojas e seus estoques.
Ela não altera, cria ou remove nenhum NPC de Gelo, Noatun ou Kefra.
