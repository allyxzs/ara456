# Changelog — ARA 456 Chaveiro

## 1.0.0 — 2026-12-14

- Primeira versão: inventário local de chaves SSH e certificados usando
  somente metadados (nome, tipo, idade, permissão e expiração de
  certificado público).
- Privacidade por construção: chave privada e arquivo que pode guardar
  segredo (`.pem`, `.key`, `.p12`, `.pfx`, `.jks`) nunca são abertos —
  só `Lstat`. Conteúdo público (`.pub`, `.crt`, `.cer`) é lido com teto
  de tamanho e só o tipo/validade saem do parse; blob, comentário,
  fingerprint e assunto/emissor são descartados.
- Achados: permissão aberta em privada/segredo, pasta aberta, certificado
  expirado ou expirando em 30 dias, chave privada com mais de 730 dias,
  privada sem `.pub`, symlink não seguido, arquivo vazio.
- CLI `demo` / `scan` / `serve` / `grafico` / `help`, API JSON em
  `127.0.0.1:4560` (scan só via POST local) e interface de quadro de
  chaves da portaria, sem CDN.
- Demo fictícia determinística (12 etiquetas), gráfico SVG byte a byte,
  testes e CI em `ubuntu-24.04`.
