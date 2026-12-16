package main

// Núcleo puro do ARA 116 · Segurança Digital Básica.
// Analisa força de senha, hábitos seguros e sinais de golpe em mensagem.
// Nada aqui guarda, registra ou transmite a senha: ela entra, é medida
// em memória e some. As estimativas são educacionais (veja o README).

import (
	"math"
	"strings"
	"unicode"
)

type AnaliseSenha struct {
	Pontos        int      `json:"pontos"` // 0–100
	Nivel         string   `json:"nivel"`
	Comprimento   int      `json:"comprimento"`
	EntropiaBits  float64  `json:"entropia_bits"`
	Classes       []string `json:"classes"`
	Problemas     []string `json:"problemas"`
	Acertos       []string `json:"acertos"`
	Dicas         []string `json:"dicas"`
	TempoEstimado string   `json:"tempo_estimado"`
}

var senhasComuns = map[string]bool{
	"123456": true, "123456789": true, "12345": true, "senha": true,
	"senha123": true, "password": true, "qwerty": true, "abc123": true,
	"111111": true, "123123": true, "admin": true, "futebol": true,
	"brasil": true, "amor": true, "deus": true, "mudar123": true,
	"123mudar": true, "flamengo": true, "corinthians": true,
}

var sequencias = []string{
	"abcdefghijklmnopqrstuvwxyz", "0123456789", "qwertyuiop", "asdfghjkl", "zxcvbnm",
}

func temSequencia(s string) bool {
	baixo := strings.ToLower(s)
	for _, seq := range sequencias {
		for i := 0; i+3 <= len(seq); i++ {
			if strings.Contains(baixo, seq[i:i+3]) {
				return true
			}
		}
	}
	return false
}

func temRepeticao(s string) bool {
	runas := []rune(s)
	for i := 2; i < len(runas); i++ {
		if runas[i] == runas[i-1] && runas[i] == runas[i-2] {
			return true
		}
	}
	return false
}

func tempoHumano(segundos float64) string {
	switch {
	case segundos < 1:
		return "menos de 1 segundo"
	case segundos < 60:
		return "segundos"
	case segundos < 3600:
		return "minutos"
	case segundos < 86400:
		return "horas"
	case segundos < 86400*365:
		return "dias a meses"
	case segundos < 86400*365*100:
		return "anos a décadas"
	default:
		return "séculos (na prática, fora do alcance de força bruta)"
	}
}

// AnalisarSenha mede a senha sem guardá-la. A pontuação mistura
// comprimento, variedade de caracteres e penalidades por padrões
// que os atacantes testam primeiro.
func AnalisarSenha(senha string) AnaliseSenha {
	runas := []rune(senha)
	a := AnaliseSenha{Comprimento: len(runas)}
	var minuscula, maiuscula, digito, simbolo, espaco bool
	for _, r := range runas {
		switch {
		case unicode.IsLower(r):
			minuscula = true
		case unicode.IsUpper(r):
			maiuscula = true
		case unicode.IsDigit(r):
			digito = true
		case unicode.IsSpace(r):
			espaco = true
		default:
			simbolo = true
		}
	}
	pool := 0
	if minuscula {
		pool += 26
		a.Classes = append(a.Classes, "minúsculas")
	}
	if maiuscula {
		pool += 26
		a.Classes = append(a.Classes, "maiúsculas")
	}
	if digito {
		pool += 10
		a.Classes = append(a.Classes, "números")
	}
	if simbolo {
		pool += 33
		a.Classes = append(a.Classes, "símbolos")
	}
	if espaco {
		pool += 1
		a.Classes = append(a.Classes, "espaços (frase-senha)")
	}
	if pool == 0 {
		pool = 1
	}
	entropia := float64(len(runas)) * math.Log2(float64(pool))

	pontos := 0.0
	// comprimento é o fator que mais pesa: até 45 pontos
	pontos += math.Min(float64(len(runas)), 20) / 20 * 45
	// variedade: até 25 pontos
	pontos += float64(len(a.Classes)) / 5 * 25
	// entropia: até 30 pontos (90+ bits satura)
	pontos += math.Min(entropia, 90) / 90 * 30

	baixo := strings.ToLower(senha)
	if senhasComuns[baixo] {
		pontos = math.Min(pontos, 8)
		a.Problemas = append(a.Problemas, "Está na lista das senhas mais usadas do mundo — é das primeiras que um ataque testa.")
		entropia = math.Min(entropia, 10)
	}
	for comum := range senhasComuns {
		if comum != baixo && len(comum) >= 5 && strings.Contains(baixo, comum) {
			pontos -= 18
			a.Problemas = append(a.Problemas, "Contém uma palavra/senha comum (“"+comum+"”) — dicionários de ataque testam isso cedo.")
			break
		}
	}
	if temSequencia(senha) {
		pontos -= 12
		a.Problemas = append(a.Problemas, "Tem sequência previsível (abc, 123, qwerty...) — padrão que programas de quebra testam primeiro.")
	}
	if temRepeticao(senha) {
		pontos -= 8
		a.Problemas = append(a.Problemas, "Tem caractere repetido 3+ vezes seguidas, o que encolhe o espaço de busca.")
	}
	if len(runas) < 8 {
		a.Problemas = append(a.Problemas, "Curta demais: abaixo de 8 caracteres, força bruta vence rápido.")
	} else if len(runas) >= 14 {
		a.Acertos = append(a.Acertos, "Comprimento generoso (14+) — o fator que mais protege.")
	}
	if espaco && len(strings.Fields(senha)) >= 3 {
		a.Acertos = append(a.Acertos, "Frase-senha: várias palavras são longas E fáceis de lembrar.")
	}
	if len(a.Classes) >= 4 {
		a.Acertos = append(a.Acertos, "Mistura 4+ tipos de caractere.")
	}
	if digito && !minuscula && !maiuscula && !simbolo {
		pontos -= 15
		a.Problemas = append(a.Problemas, "Só números: o espaço de possibilidades é pequeno.")
	}
	// ano no fim é clássico demais
	if len(runas) >= 4 {
		ano := string(runas[len(runas)-4:])
		if ano >= "1950" && ano <= "2030" && digito {
			pontos -= 8
			a.Problemas = append(a.Problemas, "Termina com algo parecido com um ano — atacante testa anos primeiro.")
		}
	}

	if pontos < 0 {
		pontos = 0
	}
	if pontos > 100 {
		pontos = 100
	}
	a.Pontos = int(math.Round(pontos))
	a.EntropiaBits = math.Round(entropia*10) / 10
	switch {
	case a.Pontos < 25:
		a.Nivel = "muito fraca"
	case a.Pontos < 45:
		a.Nivel = "fraca"
	case a.Pontos < 65:
		a.Nivel = "razoável"
	case a.Pontos < 85:
		a.Nivel = "forte"
	default:
		a.Nivel = "excelente"
	}
	// Estimativa grosseira: metade do espaço de busca a 10 bilhões de
	// tentativas/segundo (ataque offline rápido). Serve para comparar,
	// não para prometer — veja a ressalva no README.
	segundos := math.Pow(2, math.Max(entropia-1, 0)) / 1e10
	a.TempoEstimado = tempoHumano(segundos)
	a.Dicas = []string{
		"Comprimento vence complexidade: uma frase-senha longa ganha de “S3nh@!” curta.",
		"Nunca reutilize: uma senha vazada num site abre os outros. Gerenciador de senhas resolve.",
		"Ative a verificação em duas etapas (2FA) onde der — é a segunda fechadura.",
	}
	return a
}

type Habito struct {
	ID     string `json:"id"`
	Texto  string `json:"texto"`
	Porque string `json:"porque"`
	Peso   int    `json:"peso"`
}

var Habitos = []Habito{
	{"gerenciador", "Uso um gerenciador de senhas", "Senhas únicas e longas sem precisar decorar.", 20},
	{"2fa", "Verificação em duas etapas (2FA) nas contas importantes", "Mesmo com a senha, o invasor fica na porta.", 20},
	{"unicas", "Nenhuma senha repetida entre sites", "Vazamento num site não vira chave dos outros.", 15},
	{"atualizacoes", "Celular e computador atualizados", "Atualização fecha buracos que golpe explora.", 10},
	{"backup", "Backup das fotos e documentos importantes", "Aparelho perdido ou sequestrado não apaga sua vida.", 10},
	{"links", "Confiro o endereço antes de clicar em link de mensagem", "Golpe mora em link parecido com o de verdade.", 10},
	{"codigos", "Nunca passo código de verificação para ninguém", "Banco e WhatsApp nunca pedem esse código.", 10},
	{"tela", "Bloqueio de tela com senha/biometria", "Celular na mesa não é celular aberto.", 5},
}

type ResultadoHabitos struct {
	Pontos         int      `json:"pontos"`
	Nivel          string   `json:"nivel"`
	Feitos         []string `json:"feitos"`
	ProximosPassos []Habito `json:"proximos_passos"`
}

func AvaliarHabitos(feitos []string) ResultadoHabitos {
	conjunto := map[string]bool{}
	for _, id := range feitos {
		conjunto[id] = true
	}
	r := ResultadoHabitos{}
	for _, h := range Habitos {
		if conjunto[h.ID] {
			r.Pontos += h.Peso
			r.Feitos = append(r.Feitos, h.ID)
		} else {
			r.ProximosPassos = append(r.ProximosPassos, h)
		}
	}
	switch {
	case r.Pontos < 35:
		r.Nivel = "começando — foque nos dois primeiros passos"
	case r.Pontos < 70:
		r.Nivel = "no caminho — faltam fechaduras importantes"
	case r.Pontos < 100:
		r.Nivel = "bem protegido — feche o que falta"
	default:
		r.Nivel = "exemplar — mantenha e ensine alguém"
	}
	return r
}

type AnaliseMensagem struct {
	Risco    int      `json:"risco"` // 0–100
	Nivel    string   `json:"nivel"`
	Sinais   []string `json:"sinais"`
	Conselho string   `json:"conselho"`
}

var sinaisGolpe = []struct {
	trechos []string
	peso    int
	sinal   string
}{
	{[]string{"urgente", "imediatamente", "última chance", "ultima chance", "expira hoje", "conta será bloqueada", "conta sera bloqueada"}, 20,
		"Pressa artificial: golpe não quer que você pare para pensar."},
	{[]string{"código de verificação", "codigo de verificacao", "me passa o código", "informe o código", "digite sua senha"}, 30,
		"Pede código ou senha: nenhuma empresa séria pede isso por mensagem."},
	{[]string{"você ganhou", "voce ganhou", "prêmio", "premio", "sorteado", "resgate agora"}, 20,
		"Prêmio surpresa: se você não participou de nada, não ganhou nada."},
	{[]string{"bit.ly", "tinyurl", "encurta", "clique aqui", "clique no link"}, 15,
		"Link encurtado ou “clique aqui”: o destino real está escondido."},
	{[]string{"pix", "transferência", "transferencia", "pague a taxa", "taxa de liberação"}, 15,
		"Pedido de dinheiro/taxa para liberar algo: clássico do golpe."},
	{[]string{"troquei de número", "novo número", "novo numero", "sou eu, mãe", "sou eu mae"}, 20,
		"“Troquei de número”: confirme por ligação para o número antigo antes de qualquer Pix."},
}

// AnalisarMensagem procura sinais conhecidos de golpe. Não é veredito:
// é um sino para você parar e confirmar por outro canal.
func AnalisarMensagem(texto string) AnaliseMensagem {
	baixo := strings.ToLower(texto)
	r := AnaliseMensagem{}
	for _, s := range sinaisGolpe {
		for _, trecho := range s.trechos {
			if strings.Contains(baixo, trecho) {
				r.Risco += s.peso
				r.Sinais = append(r.Sinais, s.sinal)
				break
			}
		}
	}
	if r.Risco > 100 {
		r.Risco = 100
	}
	switch {
	case r.Risco == 0:
		r.Nivel = "nenhum sinal conhecido"
		r.Conselho = "Nenhum sinal da nossa lista apareceu — mas lista nenhuma pega tudo. Na dúvida, confirme por outro canal."
	case r.Risco < 40:
		r.Nivel = "atenção"
		r.Conselho = "Pare e confirme por um canal que você conhece (ligue para o número oficial/antigo) antes de clicar ou pagar."
	default:
		r.Nivel = "cheiro forte de golpe"
		r.Conselho = "Não clique, não pague, não passe código. Confirme direto com a pessoa/empresa pelo canal oficial e denuncie a mensagem."
	}
	return r
}
