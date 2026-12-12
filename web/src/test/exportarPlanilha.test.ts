import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import script from "../../tools/exportar-planilha.js?raw";

const FICTICIOS = {
  mySalary: 4321,
  myFixos: [{ descricao: "Aluguel Ficticio", valor: 987, pago: true, nota: null }],
  myGeral: [{ descricao: "Padaria Inventada", valor: "55,40", tags: ["paoficticio"] }],
  myInter: [],
  myMp: { "Loja Imaginaria": 66, "2031-07": 77 },
  myFuel: [{ litros: 31 }],
  myMarket: [{ total: 219 }],
  myNaofixos: ["conserto-ficticio"],
};

const baixados: { nome: string; blob: Blob }[] = [];
let ultimoBlob: Blob;

function rodar() {
  new Function(script)();
}

function ler(blob: Blob) {
  return new Promise<string>((resolve) => {
    const leitor = new FileReader();
    leitor.onload = () => resolve(String(leitor.result));
    leitor.readAsText(blob);
  });
}

function fotografia() {
  return Object.fromEntries(Object.keys(localStorage).map((k) => [k, localStorage.getItem(k)]));
}

async function arquivo(nome: string) {
  return ler(baixados.find((b) => b.nome === nome)!.blob);
}

describe("exportar-planilha.js", () => {
  beforeEach(() => {
    baixados.length = 0;
    localStorage.clear();
    for (const [k, v] of Object.entries(FICTICIOS)) localStorage.setItem(k, JSON.stringify(v));
    localStorage.setItem("chaveExtra", JSON.stringify("segredo-ficticio"));
    URL.createObjectURL = vi.fn((b: Blob) => {
      ultimoBlob = b;
      return "blob:teste";
    });
    URL.revokeObjectURL = vi.fn();
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
      baixados.push({ nome: this.download, blob: ultimoBlob });
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it("baixa só as 8 chaves do contrato, intactas, sem mexer no localStorage", async () => {
    const antes = fotografia();
    rodar();
    expect(baixados.map((b) => b.nome)).toEqual(["planilha-dados.json", "planilha-estrutura.json"]);
    expect(JSON.parse(await arquivo("planilha-dados.json"))).toEqual({ legacy: FICTICIOS });
    expect(fotografia()).toEqual(antes);
  });

  it("chave ausente fica fora", async () => {
    localStorage.removeItem("myFuel");
    rodar();
    expect(JSON.parse(await arquivo("planilha-dados.json")).legacy).not.toHaveProperty("myFuel");
    expect(JSON.parse(await arquivo("planilha-estrutura.json"))).not.toHaveProperty("myFuel");
  });

  it("a estrutura traz nomes, tipos e quantidades, sem nenhum valor", async () => {
    rodar();
    const texto = await arquivo("planilha-estrutura.json");
    for (const valor of [
      "4321", "987", "55,40", "66", "77", "219", "31", "Aluguel", "Padaria",
      "paoficticio", "Imaginaria", "2031-07", "conserto", "segredo", "chaveExtra", "true",
    ]) {
      expect(texto).not.toContain(valor);
    }
    const estrutura = JSON.parse(texto);
    expect(estrutura.myFixos).toEqual({
      tipo: "array",
      quantidade: 1,
      campos: [
        { nome: "descricao", tipo: "string" },
        { nome: "valor", tipo: "number" },
        { nome: "pago", tipo: "boolean" },
        { nome: "nota", tipo: "null" },
      ],
    });
    expect(estrutura.myMp.campos).toEqual([{ nome: "<oculto>", tipo: "number" }]);
  });

  it("JSON inválido avisa a chave e não baixa nada", () => {
    localStorage.setItem("myMarket", "{quebrado");
    const antes = fotografia();
    const aviso = vi.spyOn(window, "alert").mockImplementation(() => {});
    rodar();
    expect(aviso).toHaveBeenCalledWith("A chave myMarket não é um JSON válido. Nada foi baixado.");
    expect(baixados).toEqual([]);
    expect(fotografia()).toEqual(antes);
  });
});
