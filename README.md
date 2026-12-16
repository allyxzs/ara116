# ARA 116 · Segurança Digital Básica

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo do ARA 116 — um escudo com sinal de certo">

**Senhas, golpes e hábitos seguros para todos — medidor de força, checklist de hábitos e farejador de golpe, tudo só na sua máquina.**

Senha forte não é senha esquisita: é senha **longa, única e guardada num
gerenciador**, com verificação em duas etapas por cima. O ARA 116 ensina isso
na prática: você testa uma senha e vê o medidor-herói reagir (com os motivos,
não só o número), marca seus hábitos de segurança e recebe os próximos passos
de maior impacto, e cola uma mensagem suspeita para farejar os sinais
clássicos de golpe — pressa artificial, pedido de código, prêmio surpresa,
“troquei de número”.

Tudo roda local e privado, só em `127.0.0.1:1160`, sem rede externa, sem CDN e
sem nenhuma dependência — só a biblioteca padrão do Go.

> **Ressalva honesta:** pontuação de força de senha é uma **estimativa
> educacional**, não uma garantia. Ela compara senhas entre si com regras
> simplificadas (comprimento, variedade, padrões conhecidos, entropia
> aproximada) e o tempo de força bruta assume um ataque offline rápido
> hipotético — no mundo real, o tempo varia enormemente conforme o sistema
> atacado, e a maioria dos golpes nem tenta força bruta: eles pedem a senha
> para você. O que protege de verdade é o conjunto: senha longa e única por
> site, gerenciador de senhas e verificação em duas etapas (2FA). Este agente
> não substitui essas práticas nem uma orientação de segurança profissional.

## O que ele faz

- **Medidor de força de senha** (0–100, número gigante): comprimento pesa
  mais, variedade conta, e padrões que atacantes testam primeiro derrubam a
  nota — senha comum de lista mundial, palavra de dicionário, sequência
  (`abc`, `123`, `qwerty`), repetição, só números, ano no fim. Frase-senha
  longa é reconhecida e elogiada. Cada problema e cada acerto vem explicado.
- **Checklist de hábitos seguros** com placar ponderado: gerenciador de
  senhas e 2FA valem mais que bloqueio de tela — e a lista de próximos passos
  sai ordenada por impacto, cada um com o porquê.
- **Farejador de golpe**: cole a mensagem e receba risco 0–100, os sinais
  encontrados e o conselho prático (não clicar, não pagar, não passar código,
  confirmar por outro canal). Não é veredito: é um sino para parar e pensar.

## Demonstração (trecho real de `./bin/ara116 demo`, senhas fictícias)

```text
  “123456”                           0/100 · muito fraca · ~10 bits · força bruta: menos de 1 segundo
      ✗ Está na lista das senhas mais usadas do mundo — é das primeiras que um ataque testa.
  “futebol2024”                     28/100 · fraca · ~57 bits · força bruta: dias a meses
      ✗ Contém uma palavra/senha comum (“futebol”) — dicionários de ataque testam isso cedo.
      ✗ Termina com algo parecido com um ano — atacante testa anos primeiro.
  “Cavalo!Papel7”                   78/100 · forte · ~85 bits
  “rio pedra nuvem bicicleta 42”    90/100 · excelente · ~146 bits
      ✓ Frase-senha: várias palavras são longas E fáceis de lembrar.

Mensagem suspeita de exemplo: risco 65/100 (cheiro forte de golpe).
  ⚠ Pressa artificial: golpe não quer que você pare para pensar.
  ⚠ Pede código ou senha: nenhuma empresa séria pede isso por mensagem.
```

![print da interface](assets/print.png)

![gráfico: pontuação das senhas fictícias](assets/grafico.svg)

## Como rodar

Requer Go 1.22 ou mais novo. Nada para baixar.

```sh
./bin/ara116 demo                                  # senhas fictícias + hábitos + golpe de exemplo
./bin/ara116 avaliar exemplo/avaliacao-exemplo.json
./bin/ara116 grafico assets/grafico.svg            # gráfico determinístico
./bin/ara116 serve                                 # página em http://127.0.0.1:1160
make check                                         # vet + testes + gráfico + demo + exemplo
```

## API local (127.0.0.1:1160)

| Rota | O que devolve |
|---|---|
| `GET /` | a página interativa |
| `GET /api/health` | `{"ok":true,"agente":"ara116","porta":1160}` |
| `GET /api/demo` | análises das senhas fictícias, hábitos e exemplo |
| `POST /api/avaliar` | `{"senha":"..."}` → análise (a senha não é ecoada nem guardada) |
| `POST /api/habitos` | `{"feitos":["2fa","gerenciador"]}` → placar e próximos passos |
| `POST /api/mensagem` | `{"texto":"..."}` → risco, sinais e conselho |

## Testes

```sh
go vet ./... && go test ./... -count=1   # ou: make test
```

14 testes cobrindo o medidor (senha comum zerada, frase-senha forte, ordem
crescente da demo, penalidades de sequência/repetição/ano, senha vazia),
hábitos (0, parcial ponderado, 100), farejador (golpe clássico acende,
mensagem comum não pontua), demo e gráfico determinísticos e o servidor
(health/demo/POSTs/página/JSON inválido), incluindo a garantia de que a
resposta da API **não ecoa a senha enviada**.

## Privacidade

A senha digitada vai só para `127.0.0.1` (esta máquina), é medida em memória
e descartada: não é guardada em disco, não entra em log e não aparece na
resposta. Mesmo assim, prefira testar uma senha inventada — e guarde a regra
para a vida: **nunca digite sua senha real em site nenhum que prometa
“testar a força” dela**. Nenhum dado sai da máquina; a página não carrega nada
de fora.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
