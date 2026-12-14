<div align="center">
  <img src="assets/logo.svg" width="820" alt="ARA 456 — Chaveiro">
  <p><strong>🔑 Cada chave no seu gancho, nenhum segredo na etiqueta.</strong></p>
  <p>Inventário local de chaves SSH e certificados em Go (só biblioteca padrão),
  usando <strong>somente metadados</strong>: nome, tipo, idade, permissão e expiração
  de certificado público. <strong>Chave privada nunca é aberta</strong> — e arquivo que
  pode guardar segredo também não. Sem rede, sem nuvem, sem telemetria.</p>
  <p>
    <img alt="Go 1.22" src="https://img.shields.io/badge/Go-1.22-00ADD8">
    <img alt="Testes" src="https://img.shields.io/badge/testes-13%2F13-brightgreen">
    <img alt="Porta" src="https://img.shields.io/badge/web-127.0.0.1%3A4560-2e6b4f">
    <img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue">
  </p>
  <img src="assets/demo.gif" width="820" alt="Demo do ARA 456 Chaveiro: quadro de madeira da portaria com ganchos de latão numerados; etiquetas de papel são penduradas uma a uma com nome, permissão ou expiração e selo de estado, e o livro de ocorrências registra 2 críticos, 1 alto, 2 avisos e 2 infos">
</div>

## O que é

O **Chaveiro** é o ARA 456 da família 4xx (ferramentas de dev locais e
privadas). Ele responde, como o quadro de chaves de uma portaria: **o que
está pendurado aqui, desde quando, com que permissão — e o que já venceu
ou está exposto?** É inventário e higiene de chaves/certificados, não um
cofre: ele não guarda, não usa e nem lê segredo nenhum.

A interface é o **quadro da portaria**: parede verde-escura, quadro de
madeira com moldura, **ganchos de latão numerados** e uma **etiqueta de
papel pautado** pendurada em cada um — furo reforçado, barbante, leve giro,
nome, categoria/tipo, permissão, idade e expiração quando é certificado
público, com selo `em ordem` / `revisar` / `agir agora` / `anotado`.
Embaixo, o **livro de ocorrências** pautado lista os achados por
severidade, com o número do gancho.

## Privacidade (a regra da portaria)

Esta é a parte que importa — o desenho inteiro existe para ela:

| Arquivo | O Chaveiro faz |
| --- | --- |
| Chave privada (`id_*`, `*_rsa`…) | **Nunca abre.** Só `Lstat`: nome, permissão, data, tamanho. O tipo é inferido do nome. |
| `.pem` / `.key` / `.p12` / `.pfx` / `.jks` | **Nunca abre** (pode guardar segredo). Só metadados. |
| `known_hosts`, `authorized_keys`, `config` | Não lê o conteúdo. Só metadados. |
| Chave pública `.pub` | Lê só o primeiro campo (o tipo). Blob e comentário — que costuma ser e-mail — são descartados sem exibição, sem fingerprint. |
| Certificado SSH `*-cert.pub` | Lê tipo e validade do blob público; nonce, principals e key-id são pulados sem guardar. |
| Certificado `.crt` / `.cer` / `.cert` | Lê primeiro só o cabeçalho PEM: se não for `CERTIFICATE`, para aí e trata como segredo potencial. Sendo certificado, só a expiração sai do parse — assunto, emissor e serial não são exibidos. |
| Link simbólico | Nunca é seguido; vira ocorrência no livro. |

Há um teste que prova a regra: chave privada e `.pem` com permissão
`0000` (ilegíveis) e um marcador dentro — o scan funciona, o marcador não
aparece em texto nem JSON. Outro teste garante que o assunto de um
certificado X.509 real (gerado no próprio teste) não vaza.

O servidor escuta **só em `127.0.0.1:4560`**, sem CDN nem fonte externa, e
o scan pela web exige `POST` com `Host`/`Origin` locais — um site aberto
no mesmo navegador não dispara inventário da sua pasta.

## Valores reais da demo

A demo é um **quadro fictício e determinístico** (referência fixa
2026-12-14; nenhum arquivo real é tocado): os mesmos números em qualquer
máquina, conferidos pelos testes e pelo gráfico.

| Medida | Valor |
| --- | --- |
| Etiquetas no quadro | **12** |
| Chaves privadas (não abertas) | **3** (`id_ed25519`, `id_rsa`, `id_ecdsa`) |
| Chaves públicas | **2** |
| Certificados públicos | **4** (3 X.509 + 1 SSH) |
| Segredos potenciais (não abertos) | **2** (`deploy.pem`, `backup.p12`) |
| Achados | **7** — 2 críticos · 1 alto · 2 avisos · 2 infos |
| Críticos | `id_rsa` com permissão `0644` · `legado.crt` expirado há 43 dias |
| Expirando em ≤ 30 dias | `api.crt` (22 dias) |
| Chave antiga (> 730 dias) | `id_rsa` (1383 dias) |
| Veredito | “Quadro com ganchos em risco: corrija permissão aberta e certificado vencido antes de qualquer outra coisa.” |

![Print do quadro da portaria da demo](assets/print.png)

![Gráfico gerado da demo](assets/grafico.svg)

## Como rodar

Requer **Go 1.22+**. Nada para instalar além disso (zero dependências: só
a biblioteca padrão).

```sh
./bin/ara456 demo                  # quadro fictício determinístico
./bin/ara456 demo --json           # idem, relatório em JSON
./bin/ara456 scan                  # inventaria ~/.ssh (só metadados)
./bin/ara456 scan ~/certs --json   # inventaria outra pasta, em JSON
./bin/ara456 serve                 # quadro da portaria em http://127.0.0.1:4560
./bin/ara456 grafico               # regenera assets/grafico.svg
./bin/ara456 help                  # ajuda
```

Na primeira chamada o lançador `bin/ara456` compila o binário (cache em
`bin/.ara456-bin`, fora do Git) e executa a partir do seu diretório atual,
então caminhos relativos de `scan` funcionam como esperado.

Atalhos pelo `Makefile` (com TABs, como manda o figurino):
`make test`, `make demo`, `make serve`, `make grafico`, `make assets`,
`make check`.

## O que o scan olha (documentado, sem chute)

A pasta indicada e subpastas rasas (profundidade ≤ 2, sem pastas ocultas,
sem seguir links). Entram no quadro apenas os nomes reconhecidos da
tabela de privacidade acima; o resto é contado como ignorado. Achados:

- **Crítico** — chave privada legível por grupo/outros; certificado
  público expirado.
- **Alto** — segredo potencial com permissão aberta; a própria pasta
  acessível a grupo/outros (o esperado é `0700`).
- **Aviso** — certificado expirando em até 30 dias; chave privada com
  mais de 730 dias (planeje a rotação); link simbólico; arquivo vazio;
  conteúdo público ilegível.
- **Info** — privada sem a `.pub` correspondente; pacote PKCS#12
  (expiração desconhecida, porque ele não é aberto).

## API JSON (local)

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | quadro da portaria (HTML embutido) |
| `/api/saude` | GET | `200` com serviço, endereço e regra de privacidade |
| `/api/demo` | GET | `200` com o relatório da demo fictícia |
| `/api/scan` | POST `{"pasta":"~/.ssh"}` | `200` com o relatório; `400` se a pasta não existe ou o corpo é inválido |
| qualquer outra | — | `404`; método errado numa rota conhecida, `405` |

## Limitações honestas

- **Tipo pelo nome**: como a privada nunca é aberta, o algoritmo dela é
  inferido do nome convencional (`id_ed25519`, `id_rsa`…). Nome fora do
  padrão cai em “desconhecido (não aberto)” — preferimos não saber a abrir.
- **`.pem` é opaco de propósito**: um `.pem` pode ser só certificado
  público, mas também pode ser chave privada; sem abrir, não dá para
  saber — então ele nunca é aberto e a expiração dele fica desconhecida.
  Para ver expiração, guarde o certificado público como `.crt`.
- **`.crt`/`.cer` são tratados como públicos por extensão.** Se alguém
  guardar chave privada com essa extensão, o cabeçalho PEM é conferido
  antes de ler o resto e o arquivo vira “segredo potencial” sem exibição
  — mas a convenção continua sendo: privada não se nomeia `.crt`.
- **Idade é do arquivo** (última modificação), não da geração da chave;
  copiar a chave zera a idade aparente.
- Não verifica senha/frase-senha da privada, não testa se a chave
  funciona, não revoga nem rotaciona nada: é inventário, não cofre.
- Certificado SSH de algoritmo exótico pode ficar sem validade lida
  (vira aviso, nunca chute).

## Estrutura

```
main.go          CLI demo/scan/serve/grafico/help
modelo.go        etiquetas, achados, resumo, veredito, saída em texto
scan.go          varredura que nunca abre privada/segredo
parse.go         só conteúdo público: tipo da .pub, validade de cert. SSH/X.509
demo.go          quadro fictício determinístico
grafico.go       SVG determinístico da demo
web.go           servidor 127.0.0.1:4560 e API JSON
pagina.go        quadro da portaria (HTML/CSS/JS embutidos, sem CDN)
chaveiro_test.go 13 testes, incluindo a prova de não-leitura
tools/make_gifs.py  gera demo.gif/print.png (820×460, PIL)
assets/          logo.svg · demo.gif · print.png · grafico.svg
```

## Licença

MIT — veja [LICENSE](LICENSE). Projeto da família ARA de allyxzs,
ferramenta de dev local e privada: roda na sua máquina e o inventário
nunca sai dela.
