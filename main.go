package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "ara116 1.0.0"

func ajuda() {
	fmt.Println("ARA 116 · Segurança Digital Básica — senhas, golpes e hábitos seguros")
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  ara116 demo                          senhas fictícias medidas + hábitos + golpe de exemplo")
	fmt.Println("  ara116 avaliar <avaliacao.json>      avalia senha fictícia/hábitos/mensagem do arquivo")
	fmt.Println("  ara116 grafico <arquivo.svg>         gráfico determinístico")
	fmt.Printf("  ara116 serve                         página local em http://127.0.0.1:%d\n", porta)
	fmt.Println("  ara116 --version                     versão")
}

func main() {
	args := os.Args[1:]
	comando := "ajuda"
	if len(args) > 0 {
		comando = args[0]
	}
	var err error
	switch comando {
	case "demo":
		fmt.Print(textoDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		err = os.WriteFile(destino, []byte(graficoSVG()), 0o644)
		if err == nil {
			fmt.Println("gráfico escrito em", destino)
		}
	case "avaliar":
		if len(args) < 2 {
			err = fmt.Errorf("informe o arquivo: ara116 avaliar exemplo/avaliacao-exemplo.json")
			break
		}
		var dados []byte
		dados, err = os.ReadFile(args[1])
		if err != nil {
			break
		}
		var pedido struct {
			Senha    string   `json:"senha"`
			Habitos  []string `json:"habitos"`
			Mensagem string   `json:"mensagem"`
		}
		if err = json.Unmarshal(dados, &pedido); err != nil {
			break
		}
		if pedido.Senha != "" {
			a := AnalisarSenha(pedido.Senha)
			fmt.Printf("Senha (fictícia): %d/100 · %s · ~%.0f bits · força bruta: %s\n",
				a.Pontos, a.Nivel, a.EntropiaBits, a.TempoEstimado)
			for _, p := range a.Problemas {
				fmt.Println("  ✗", p)
			}
			for _, ac := range a.Acertos {
				fmt.Println("  ✓", ac)
			}
		}
		if len(pedido.Habitos) > 0 {
			h := AvaliarHabitos(pedido.Habitos)
			fmt.Printf("Hábitos: %d/100 — %s\n", h.Pontos, h.Nivel)
		}
		if pedido.Mensagem != "" {
			m := AnalisarMensagem(pedido.Mensagem)
			fmt.Printf("Mensagem: risco %d/100 (%s)\n", m.Risco, m.Nivel)
			for _, s := range m.Sinais {
				fmt.Println("  ⚠", s)
			}
			fmt.Println(" ", m.Conselho)
		}
	case "serve":
		err = servir()
	case "--version", "-v":
		fmt.Println(versao)
	default:
		ajuda()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}
}
