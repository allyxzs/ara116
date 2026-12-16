package main

import (
	"strings"
	"testing"
)

func TestSenhaComumMuitoFraca(t *testing.T) {
	a := AnalisarSenha("123456")
	if a.Pontos > 10 || a.Nivel != "muito fraca" {
		t.Fatalf("123456 deveria ser muito fraca, veio %d %s", a.Pontos, a.Nivel)
	}
	if len(a.Problemas) == 0 {
		t.Fatal("deveria listar problemas")
	}
}

func TestFraseSenhaForte(t *testing.T) {
	a := AnalisarSenha("rio pedra nuvem bicicleta 42")
	if a.Pontos < 65 {
		t.Fatalf("frase-senha longa deveria pontuar bem, veio %d", a.Pontos)
	}
	achou := false
	for _, ac := range a.Acertos {
		if strings.Contains(ac, "Frase-senha") {
			achou = true
		}
	}
	if !achou {
		t.Fatal("deveria reconhecer a frase-senha")
	}
}

func TestOrdemDasSenhasDemo(t *testing.T) {
	anterior := -1
	for _, s := range senhasDemo {
		a := AnalisarSenha(s)
		if a.Pontos <= anterior {
			t.Fatalf("demo deveria crescer em força: %q veio %d depois de %d", s, a.Pontos, anterior)
		}
		anterior = a.Pontos
	}
}

func TestPenalidades(t *testing.T) {
	if !temSequencia("abc123") || !temSequencia("qwerty") {
		t.Fatal("sequências deveriam ser detectadas")
	}
	if !temRepeticao("aaabbb") {
		t.Fatal("repetição deveria ser detectada")
	}
	a := AnalisarSenha("futebol2024")
	achouAno := false
	for _, p := range a.Problemas {
		if strings.Contains(p, "ano") {
			achouAno = true
		}
	}
	if !achouAno {
		t.Fatal("ano no fim deveria ser apontado")
	}
}

func TestSenhaVaziaNaoQuebra(t *testing.T) {
	a := AnalisarSenha("")
	if a.Pontos < 0 || a.Pontos > 100 {
		t.Fatalf("pontos fora da faixa: %d", a.Pontos)
	}
}

func TestHabitos(t *testing.T) {
	if AvaliarHabitos(nil).Pontos != 0 {
		t.Fatal("sem hábitos, 0 pontos")
	}
	todos := []string{}
	for _, h := range Habitos {
		todos = append(todos, h.ID)
	}
	r := AvaliarHabitos(todos)
	if r.Pontos != 100 || len(r.ProximosPassos) != 0 {
		t.Fatalf("todos os hábitos = 100, veio %d", r.Pontos)
	}
	parcial := AvaliarHabitos([]string{"2fa", "gerenciador"})
	if parcial.Pontos != 40 {
		t.Fatalf("2fa+gerenciador = 40, veio %d", parcial.Pontos)
	}
}

func TestMensagemGolpe(t *testing.T) {
	m := AnalisarMensagem("URGENTE: sua conta será bloqueada! Clique aqui e informe o código de verificação.")
	if m.Risco < 40 || len(m.Sinais) < 3 {
		t.Fatalf("golpe clássico deveria acender: risco %d sinais %v", m.Risco, m.Sinais)
	}
}

func TestMensagemLimpa(t *testing.T) {
	m := AnalisarMensagem("Oi, filha! Almoço domingo aqui em casa, traz a sobremesa?")
	if m.Risco != 0 {
		t.Fatalf("mensagem comum não deveria pontuar: %d %v", m.Risco, m.Sinais)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if textoDemo() != textoDemo() {
		t.Fatal("demo não determinística")
	}
	if !strings.Contains(textoDemo(), "Ressalva honesta") {
		t.Fatal("demo deveria trazer a ressalva")
	}
	if graficoSVG() != graficoSVG() || !strings.HasPrefix(graficoSVG(), "<svg ") {
		t.Fatal("grafico não determinístico ou inválido")
	}
}
