package main

import (
	"fmt"
	"log"
	"strings"
	"github.com/gocolly/colly/v2"
)

const (
	urlTurmas		= "https://www.sigaa.ufpi.br/sigaa/public/curso/turmas.jsf"
	urlPortalComp 	= "https://www.sigaa.ufpi.br/sigaa/public/curso/portal.jsf?id=74268&lc=pt_BR"
	urlPortalAdm 	= "https://www.sigaa.ufpi.br/sigaa/public/curso/portal.jsf?id=74188&lc=pt_BR"
	urlPortalEnf 	= "https://www.sigaa.ufpi.br/sigaa/public/curso/portal.jsf?id=74292&lc=pt_BR"
	urlPortalMed 	= "https://www.sigaa.ufpi.br/sigaa/public/curso/portal.jsf?lc=pt_BR&id=63531742"
	urlBase 		= "https://www.sigaa.ufpi.br/sigaa/public/curso/"
)

type Curso struct {
	Campus string
	Nome string
	Sede string
	Modalidade string
	Coordenador string
	Url string
}

type Turma struct {
	Indice string
	Horarios []string
	Vagas string
	Docentes []string
}

type Disciplina struct {
	Turmas []Turma
	Nome string
	Codigo string
	Periodo string
}

func main () {
	disciplinas, err := getDisciplinas(urlBase+urlCienciaDaComputacaoTeresina)
	if err != nil {
		log.Fatalf("Erro ao buscar disciplinas: %v", err)
	}
	for _, val := range disciplinas {
		fmt.Printf("Disciplina: %s\t", val.Nome)
		fmt.Printf("Código: %s\n",val.Codigo)
		fmt.Printf("Periodo\tTurma\t\tDocentes\t\t\tVagas\tHorarios\n")
		for _, v := range val.Turmas {
			docentes := v.Docentes
			horarios := v.Horarios
			if len(docentes) == 0 {
				docentes = []string{"NENHUM DOCENTE DEFINIDO"}
			}
			if len(horarios) == 0 {
				horarios = []string{"NENHUM HORARIO DEFINIDO"}
			}
			fmt.Printf("%s\t%s\t%v\t%s\t%s\n", val.Periodo, v.Indice, docentes, v.Vagas, v.Horarios)
		}
		fmt.Println()
	}
}

// Recebe o link do portal do curso no sigaa e retorna um slice das disciplinas da grade do curso
func getDisciplinas (link string) ([]Disciplina, error) {
	// Cria um novo coletor e adiciona algumas configurações básicas
	c := colly.NewCollector(
		colly.AllowURLRevisit(),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"),
	)

	// Entrar na aba turmas 
	c.OnHTML("form#formMenu", func(h *colly.HTMLElement) {
		// Se eu játiver entrado na aba turmas, não entra mais 
		if strings.Contains(h.Request.URL.Path, "turmas.jsf") {
			return
		}
		link := h.ChildAttr("ul a.turma", "href")
		h.Request.Visit(h.Request.AbsoluteURL(link))
	})

	// Clica em buscar para abrir a listagem de turmas
	clicou := false
	c.OnHTML("form#form", func(h *colly.HTMLElement) {
		if clicou {
			return
		}
		clicou = true
		inputNames := h.ChildAttrs("table.formulario tfoot tr td input", "name")
		dados := map[string]string {
			"form"					: "form",
			"form:id"				: h.ChildAttr("table.formulario tbody td input#form\\:id" , "value"),
			"form:lc"				: h.ChildAttr("table.formulario tbody td input#form\\:lc", "value"),
			"form:inputAno"			: h.ChildAttr("table.formulario tbody td input#form\\:inputAno" , "value"),
			"form:inputPeriodo"		: h.ChildAttr("table.formulario tbody td option[selected=\"selected\"]", "value"),
			inputNames[0]			: h.ChildAttr(fmt.Sprintf("table.formulario tfoot tr input[name=\"%s\"]", inputNames[0]), "value"),
			inputNames[1]			: h.ChildAttr(fmt.Sprintf("table.formulario tfoot tr input[name=\"%s\"]", inputNames[1]), "value"),
			inputNames[2]			: h.ChildAttr(fmt.Sprintf("table.formulario tfoot tr input[name=\"%s\"]", inputNames[2]), "value"),
			"javax.faces.ViewState"	: h.ChildAttr("input[name=\"javax.faces.ViewState\"]", "value"),
		}
		h.Request.Post(urlTurmas, dados)
	})

	// Preenche os dados de Turmas e Disciplinas
	var disciplinas []Disciplina	
	c.OnHTML("div#turmasAbertas table.listagem", func(h *colly.HTMLElement) {
		aux := strings.FieldsFunc(h.ChildText("thead tr td a"), func(r rune) bool { return r == '-' })
		codigo := strings.TrimSpace(aux[0])
		nome := strings.TrimSpace(aux[1])
		periodo := h.ChildText("tbody tr td.anoPeriodo")
		var turmas []Turma
		h.ForEach("tbody tr", func(_ int, e *colly.HTMLElement) {
			turma := Turma{}
			turma.Indice = e.ChildText("td[align=\"center\"]")
			turma.Horarios = nil
			texto := strings.TrimSpace(e.ChildText("td.horario"))
			if texto != "" {
				horarios := strings.Fields(texto)
				for i := range horarios {
					horarios[i] = strings.TrimSpace(horarios[i])
				}
				turma.Horarios = horarios
			}
			turma.Vagas = e.ChildText("td.colVagas")
			turma.Docentes = nil
			texto = strings.TrimSpace(e.ChildText("td.nome"))
			if texto != "" {
				docentes := strings.Split(texto, ",")
				for i := range docentes {
					docentes[i] = strings.TrimSpace(docentes[i])
				}
				turma.Docentes = docentes
			}
			turmas = append(turmas, turma)
		})
		aux = strings.Fields(periodo)
		periodo = aux[0]
		disciplina := Disciplina {
			Turmas: turmas,
			Nome: nome,
			Codigo: codigo,
			Periodo: periodo,
		}
		disciplinas = append(disciplinas, disciplina)
	})

	c.Visit(link)
	if len(disciplinas) == 0 {
		return nil, fmt.Errorf("Nenhuma disciplina encontrada")
	}
	return disciplinas, nil
}

// Código utilizado para pegar os dados dos cursos e gerar as constantes de URL
func GetCursos () []Curso {
	c := colly.NewCollector(
		colly.AllowURLRevisit(),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"),
	)
	var campus string
	var cursos []Curso
	c.OnHTML("table.listagem" , func(h *colly.HTMLElement){
		h.ForEach("tbody tr", func(_ int, e *colly.HTMLElement) {
			if e.ChildAttr("td", "class") == "subFormulario" {
				campus = strings.TrimSpace(e.ChildText("td.subFormulario"))
				return
			}
			curso := Curso{
				Campus:      campus,
				Nome:        strings.TrimSpace(e.ChildText("td:nth-child(1)")),
				Sede:        strings.TrimSpace(e.ChildText("td:nth-child(2)")),
				Modalidade:  strings.TrimSpace(e.ChildText("td:nth-child(3)")),
				Coordenador: strings.TrimSpace(e.ChildText("td:nth-child(4)")),
				Url:         strings.TrimSpace(e.ChildAttr("td a", "href")),
			}
			cursos = append(cursos, curso)
		})	
	})
	c.Visit("https://www.sigaa.ufpi.br/sigaa/public/curso/lista.jsf?nivel=G&aba=p-graduacao")
	return cursos
}
