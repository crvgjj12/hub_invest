import { useEffect, useState } from "react";

type Estado = { tipo: "carregando" } | { tipo: "ok"; versao: string } | { tipo: "erro"; mensagem: string };

function App() {
  const [estado, setEstado] = useState<Estado>({ tipo: "carregando" });

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/health", { signal: controller.signal })
      .then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.json() as Promise<{ status: string; version?: string }>;
      })
      .then((d) => setEstado({ tipo: "ok", versao: d.version ?? "dev" }))
      .catch((e: unknown) => {
        if (e instanceof DOMException && e.name === "AbortError") return;
        setEstado({ tipo: "erro", mensagem: "API não respondeu" });
      });
    return () => controller.abort();
  }, []);

  return (
    <main>
      <h1>hub_invest</h1>
      <p>Base do app. As telas entram em F01.</p>
      <p role="status">
        {estado.tipo === "carregando" && "Verificando a API…"}
        {estado.tipo === "ok" && `API no ar (${estado.versao}).`}
        {estado.tipo === "erro" && estado.mensagem}
      </p>
    </main>
  );
}

export default App;
