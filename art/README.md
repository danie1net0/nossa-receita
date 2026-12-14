# Artes

Pixel art 16-bit: as caixas de arquivo são os arquivos que a Receita publica, o
gopher com a lupa é a carga que lê e confere cada registro, e o cilindro é o
banco onde tudo termina.

| Arquivo | Tamanho | Onde é usado |
|---|---|---|
| [`avatar-512.png`](avatar-512.png) | 512×512 | Original, de onde saem os outros tamanhos |
| [`avatar-4096x4096.png`](avatar-4096x4096.png) | 4096×4096 | Master do avatar, ampliado do original |
| [`avatar-256.png`](avatar-256.png) | 256×256 | Avatar do projeto no GitLab |
| [`banner-1280x640.png`](banner-1280x640.png) | 1280×640 | Topo do README e *social preview* do GitHub |
| [`banner-4320x2160.png`](banner-4320x2160.png) | 4320×2160 | Master do banner, para recortes e impressão |

Paleta: fundo grafite `#242b33`, objetos em marfim com sombra cinza-ardósia,
destaques em coral `#dd5e53` e o ciano do Go no gopher.

O avatar de 256 px é o que o GitLab aceita, cujo limite é 200 KB. Para gerar
outro tamanho a partir do original:

```console
$ sips -Z 256 avatar-512.png --out avatar-256.png
```

Os masters de 4320×2160 e 4096×4096 saíram da ampliação do banner de 1280×640 e
do avatar de 512×512, que são as maiores cópias que restaram: o original do
banner em 21:9 se perdeu. A grade de pixels foi preservada e nada de novo foi
desenhado, mas as áreas chapadas ganharam uma leve variação que o desenho não
tinha — para o que depende do pixel exato, a referência continua sendo o
arquivo menor.

Nenhuma das duas leva o nome do projeto: o nome já vem ao lado da imagem nos
dois sites.
