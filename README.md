# WYD Go — Patch Notes HML 0.0.1

> Base de homologação para o WYD Go. Este documento descreve o que já está
> disponível para teste; não representa ainda um lançamento público.

## Servidor e persistência

- Servidores Go para jogo (TM), persistência (DB), billing e web já integrados
  ao PostgreSQL.
- Login, seleção/criação de personagem e persistência de conta/personagem
  disponíveis para homologação.
- Catálogo de itens, efeitos, preços, taxas de refino e receitas de composição
  podem ser recarregados pelo banco sem reiniciar a TM.
- Perfis de conta fechados por `ENUM`: `player`, `mod`, `developer` e `admin`.
- Gold suportado até **999.999.999.999**.
- Pilhas de itens limitadas a **9.999** no servidor e no cliente.
- Divisão de pilha suportada dentro desse limite.

## Cliente e compatibilidade

- Runtime WYD 769 utilizado na HML, com comunicação pelo protocolo legado.
- Limite visual e operacional de pilha alinhado em 9.999 unidades.
- Textos do painel/notice tratados para Windows-1252, preservando acentos em
  avisos novos.
- Painel de composição do cliente habilitado para as receitas controladas pela
  TM.

## Administração e consultas

- Comandos administrativos sob `/a`, incluindo criação de item, equipamento,
  teleporte, alteração de nível, aviso global e limpeza de inventário.
- `/a notice <texto>` envia um aviso global.
- `/cp`, `/nt`, `/kt`, `/fame` e `/guild` mostram os dados vivos do próprio
  personagem no painel de aviso.
- `/nobuff` disponível para administradores durante testes de consumíveis.

## Composição

### Anct

- Receita genérica para arma +9 com quatro boosters +7 a +10 e uma jóia.
- O tipo de booster define a chance; boosters +10 oferecem a melhor taxa.
- Sucesso cria a arma Anct com a gema; falha consome os itens da receita.
- Sucessos são anunciados globalmente.

### Item +10

- Duas cópias do mesmo item +9, quatro jóias iguais, uma Pedra do Sábio e
  50.000.000 de gold.
- Chance padrão de 50%.
- No sucesso, uma das duas cópias é escolhida e vira +10; no erro, somente
  jóias, Pedra do Sábio e gold são consumidos.
- Sucesso anunciado globalmente.

### Adicional de set Arch

- Transfere o adicional de um set mortal +9 para o set Arch correspondente:
  Teia/Legionário → Rake, Mitryl/Templário → Guardiã,
  Elemental/Corvo → Destruição e Embutido/Mortal → Flamejante.
- Conjuntos base têm 33% e conjuntos avançados 45% de chance.
- Receita usa quatro Pedras da Luz; sucesso gera o destino +7 com os adicionais
  da origem.
- Sucesso anunciado globalmente.

### Adicional de arma Arch

- Transfere adicional de arma C, D ou E +9 Anct para a arma Arch equivalente
  +9 Anct, com um item +9 adicional e 100.000.000 de gold.
- Chance: arma C 20%, D 30%, E 35%.
- A validação respeita a família da arma (arco→arco, garra→garra, espada→espada
  e assim por diante); combinações incompatíveis retornam `Composição incorreta`.
- Sucesso gera a arma destino +7 com os adicionais transferidos e é anunciado
  globalmente.

### Refinação +11 a +15

- Receita no Compositor com item origem +11 a +14, quatro Refinações
  Abençoadas e 10.000.000 de gold.
- O catalisador é um Emblema da Proteção.
- Refinações Abençoadas +7, +8 e +9 são aceitas; a qualidade altera a chance.
- Falha reduz uma refinação, com piso em +10; sucesso e falha consomem os
  ingredientes.
- Sucessos +11 a +15 são anunciados globalmente.

## Poeiras de refino

- **Poeira de Ori:** refina do +0 ao +6. Em +6 ou mais, o item é recusado sem
  consumir a poeira.
- **Poeira de Lac:** começa no +6 e leva equipamentos comuns até +9.
- **Brincos, colares, cintos, amuletos, planetas e Pedra Espiritual:** usam Lac
  em +9→+10 (10%) e +10→+11 (15%).
- Falha nas tentativas de Lac +9→+10 ou +10→+11 desses acessórios consome a
  Poeira de Lac e reinicia o item em **+0**, sem pity acumulado.

## Mundo e conteúdo em teste

- NPCs de composição em Armia e painel de composição padronizado para as
  receitas controladas pela TM.
- NPCs de itens para testes de Mortal, armas, acessórios, montarias, fadas e
  consumíveis.
- Ajustes de cadência de IA e respawn de monstros realizados para a HML.
- Consumíveis, fadas, pets, trajes e demais itens seguem em validação visual e
  funcional contra o catálogo do cliente.

## Ainda pendente de homologação ampla

- Paridade completa de combate e skills.
- Revisão de todos os consumíveis, buffs e ícones.
- Validação visual final de meshes de trajes, pets e itens especiais.
- Fluxo completo de item único: criação, drop, inventário, guarda-carga e troca
  P2P com prevenção definitiva de duplicação.
- Testes integrados de quests, mapas e NPCs com o cliente.
