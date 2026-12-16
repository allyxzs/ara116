package main

import "fmt"

// Senhas fictícias da demonstração (nenhuma é de verdade).
var senhasDemo = []string{
	"123456",
	"futebol2024",
	"Cavalo!Papel7",
	"rio pedra nuvem bicicleta 42",
}

func textoDemo() string {
	s := "ARA 116 · Segurança Digital Básica — demonstração (tudo fictício, referência 2026-12-16)\n\n"
	s += "Senha forte não é senha esquisita: é senha LONGA, ÚNICA e guardada\n"
	s += "num gerenciador — com verificação em duas etapas por cima.\n\n"
	s += "Medindo quatro senhas fictícias (a sua de verdade, só na página local):\n"
	for _, senha := range senhasDemo {
		a := AnalisarSenha(senha)
		s += fmt.Sprintf("\n  %-32s %3d/100 · %s · ~%.0f bits · força bruta: %s\n",
			"“"+senha+"”", a.Pontos, a.Nivel, a.EntropiaBits, a.TempoEstimado)
		for _, p := range a.Problemas {
			s += "      ✗ " + p + "\n"
		}
		for _, ac := range a.Acertos {
			s += "      ✓ " + ac + "\n"
		}
	}
	h := AvaliarHabitos([]string{"2fa", "atualizacoes", "tela"})
	s += fmt.Sprintf("\nHábitos (exemplo): %d/100 — %s.\n", h.Pontos, h.Nivel)
	s += "Próximos passos de maior impacto:\n"
	for _, p := range h.ProximosPassos[:2] {
		s += fmt.Sprintf("  - %s (%s)\n", p.Texto, p.Porque)
	}
	m := AnalisarMensagem("URGENTE: sua conta será bloqueada! Clique aqui e informe o código de verificação.")
	s += fmt.Sprintf("\nMensagem suspeita de exemplo: risco %d/100 (%s).\n", m.Risco, m.Nivel)
	for _, sinal := range m.Sinais {
		s += "  ⚠ " + sinal + "\n"
	}
	s += "\nRessalva honesta: pontuação de senha é estimativa educacional, não\n"
	s += "garantia. O que protege de verdade é comprimento + unicidade +\n"
	s += "gerenciador + 2FA. Este agente nunca guarda nem transmite senha.\n"
	return s
}
