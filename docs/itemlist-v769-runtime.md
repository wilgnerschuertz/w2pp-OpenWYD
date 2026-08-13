# Estrutura atual do `ItemList.bin` — runtime v769

Fonte analisada:

`C:\Users\Wilgner\Documents\v769ClientRelease\v769ClientRelease\ItemList.bin`

## Resumo

| Propriedade | Valor |
|---|---:|
| Tamanho do arquivo | 1.066.004 bytes |
| Codificação | XOR `0x5A` |
| Tamanho do registro | 164 bytes |
| Registros reservados | 6.500 |
| Dados finais reservados | 4 bytes |
| Itens preenchidos | 3.507 |
| Formato | Legado WYD 760/7.69 |

O tamanho é calculado assim:

```text
6.500 × 164 + 4 = 1.066.004 bytes
```

O cliente decodifica cada byte com:

```text
decoded = encoded ^ 0x5A
```

Os quatro bytes finais são reservados e não fazem parte de um item.

## Registro `STRUCT_ITEMLIST`

Cada item ocupa 164 bytes, usando alinhamento little-endian x86/MSVC.

| Offset | Tamanho | Campo |
|---:|---:|---|
| `0` | 64 | Nome do item (`char[64]`) |
| `64` | 2 | Mesh (`short`) |
| `66` | 2 | Textura (`short`) |
| `68` | 2 | Efeito visual (`short`) |
| `70` | 2 | Nível requerido (`short`) |
| `72` | 2 | Força requerida (`short`) |
| `74` | 2 | Inteligência requerida (`short`) |
| `76` | 2 | Destreza requerida (`short`) |
| `78` | 2 | Constituição requerida (`short`) |
| `80` | 48 | 12 efeitos estáticos (`12 × 4 bytes`) |
| `128` | 4 | Preço (`int`) |
| `132` | 2 | Código único (`short`) |
| `134` | 2 | Campo legado/reservado (`short`) |
| `136` | 4 | Máscara de posição (`int`) |
| `140` | 2 | Item extra/resultado (`short`) |
| `142` | 2 | Grau/refinação (`short`) |
| `144` | 4 | Campo legado/reservado (`int`) |
| `148` | 2 | Tipo do item (`short`) |
| `150` | 2 | Dados do tipo (`short`) |
| `152` | 2 | Campo legado/reservado (`short`) |
| `154` | 2 | Campo legado/reservado (`short`) |
| `156` | 8 | Valores adicionais legados (`4 × unsigned short`) |

## Efeitos

Os efeitos começam no offset `80`. Cada efeito ocupa quatro bytes:

```text
short effect_id;
short value;
```

São 12 pares, nos seguintes offsets:

```text
80, 84, 88, 92, 96, 100,
104, 108, 112, 116, 120, 124
```

No catálogo do emulador esses efeitos são representados como `EF_<número>`, mas o binário do runtime contém apenas os valores numéricos.

Exemplo do item ID `1` após a decodificação:

```text
Nome: TransKnight
Mesh: 0
Efeitos principais:
EF_18  = 1
EF_27  = 1
EF_47  = 2
EF_48  = 2
EF_42  = 10
```

## Exemplos de IDs

| ID | Nome no runtime |
|---:|---|
| `1` | `TransKnight` |
| `3314` | `Frango_Assado` |
| `4139` | `Cupom_da_Sorte_H` |
| `4144` | `Baú_de_Experiência` |
| `4423` | Registro vazio no runtime atual |

## Alinhamento com o servidor

O servidor deve manter:

1. Os mesmos índices numéricos do cliente.
2. Mesh, textura, efeito visual e requisitos nos mesmos campos.
3. Os 12 pares de efeitos na mesma ordem.
4. Campos desconhecidos preservados quando forem necessários para renderização ou regras legadas.
5. Nomes em CP1252/ANSI quando forem enviados para o cliente legado.

O runtime reserva 6.500 posições, mas somente 3.507 registros possuem dados preenchidos no catálogo atual. Um ID vazio não deve ser tratado como item válido pelo servidor.

