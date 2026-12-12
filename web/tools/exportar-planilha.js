// Cole no console da planilha antiga. Só lê o localStorage e baixa dois arquivos.
(() => {
  const CHAVES = ["mySalary", "myFixos", "myGeral", "myInter", "myMp", "myFuel", "myMarket", "myNaofixos"];
  const tipoDe = (v) => (v === null ? "null" : Array.isArray(v) ? "array" : typeof v);
  // Nome de campo com dígito, espaço ou símbolo pode ser conteúdo (ex.: mês ou descrição usada como chave).
  const nomeSeguro = (n) => (/^[A-Za-z_]{1,30}$/.test(n) ? n : "<oculto>");

  const legacy = {};
  for (const chave of CHAVES) {
    const bruto = localStorage.getItem(chave);
    if (bruto === null) continue;
    try {
      legacy[chave] = JSON.parse(bruto);
    } catch {
      // Sem a mensagem do erro: ela repete um trecho do conteúdo.
      window.alert(`A chave ${chave} não é um JSON válido. Nada foi baixado.`);
      return;
    }
  }

  const estrutura = {};
  for (const [chave, valor] of Object.entries(legacy)) {
    const itens = Array.isArray(valor) ? valor : [valor];
    const campos = new Map();
    for (const item of itens) {
      const pares = tipoDe(item) === "object" ? Object.entries(item) : [["<valor>", item]];
      for (const [nome, v] of pares) {
        const campo = { nome: nome === "<valor>" ? nome : nomeSeguro(nome), tipo: tipoDe(v) };
        campos.set(`${campo.nome}:${campo.tipo}`, campo);
      }
    }
    estrutura[chave] = { tipo: tipoDe(valor), quantidade: itens.length, campos: [...campos.values()] };
  }

  const baixar = (nome, dados) => {
    const url = URL.createObjectURL(new Blob([JSON.stringify(dados, null, 2)], { type: "application/json" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = nome;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  baixar("planilha-dados.json", { legacy });
  baixar("planilha-estrutura.json", estrutura);
})();
