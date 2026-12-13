#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Testes do gerador docs/STATE.md (stdlib pura)."""
from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import importlib.util

_SPEC = importlib.util.spec_from_file_location(
    "atualizar_state", Path(__file__).resolve().parent / "atualizar-state.py")
atualizar_state = importlib.util.module_from_spec(_SPEC)
_SPEC.loader.exec_module(atualizar_state)


OPENAPI = """openapi: 3.0.3
paths:
  /a:
    get:
      operationId: getA
  /b:
    get:
      operationId: getB
  /c:
    post:
      operationId: criarC
"""

STUBS = """package httpapi

func (s *Server) GetB(w http.ResponseWriter, r *http.Request) {
	notImplemented(w)
}
"""

TASKS = """## Fase 1
- [x] uma
- [x] duas
- [ ] tres

## HX9
- [ ] quatro
"""

APP = """<Routes>
  <Route path="/" element={<A />} />
  <Route path="/contas" element={<B />} />
</Routes>
"""

PKG = """{"dependencies": {"react": "^19.3.1"}, "devDependencies": {"vite": "^8.4.0", "typescript": "~5.9.3"}}"""
GOMOD = "module exemplo\n\ngo 1.27.5\n"


class GeradorStateTest(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory()
        self.raiz = Path(self._tmp.name)
        (self.raiz / "api").mkdir()
        (self.raiz / "internal" / "httpapi").mkdir(parents=True)
        (self.raiz / "internal" / "store" / "migrations").mkdir(parents=True)
        (self.raiz / "web" / "src").mkdir(parents=True)
        (self.raiz / "openspec" / "changes" / "hub-roadmap-v2").mkdir(parents=True)
        (self.raiz / "api" / "openapi.yaml").write_text(OPENAPI, encoding="utf-8")
        (self.raiz / "internal" / "httpapi" / "unimplemented.go").write_text(STUBS, encoding="utf-8")
        for nome in ("00001_base", "00002_contas"):
            (self.raiz / "internal" / "store" / "migrations" / f"{nome}.sql").write_text("-- x", encoding="utf-8")
        (self.raiz / "web" / "src" / "App.tsx").write_text(APP, encoding="utf-8")
        (self.raiz / "web" / "package.json").write_text(PKG, encoding="utf-8")
        (self.raiz / "go.mod").write_text(GOMOD, encoding="utf-8")
        (self.raiz / "openspec" / "changes" / "hub-roadmap-v2" / "tasks.md").write_text(TASKS, encoding="utf-8")

    def tearDown(self):
        self._tmp.cleanup()

    def test_contagens(self):
        self.assertEqual(atualizar_state.contar_operacoes(self.raiz), 3)
        self.assertEqual(atualizar_state.listar_stubs(self.raiz), ["GetB"])
        self.assertEqual(atualizar_state.listar_migrations(self.raiz), ["00001_base", "00002_contas"])
        self.assertEqual(atualizar_state.listar_rotas_web(self.raiz), ["/", "/contas"])
        self.assertEqual(atualizar_state.progresso_roadmap(self.raiz),
                         [("Fase 1", 2, 1), ("HX9", 0, 1)])

    def test_texto_gerado_e_deterministico(self):
        a = atualizar_state.gerar(self.raiz)
        b = atualizar_state.gerar(self.raiz)
        self.assertEqual(a, b)
        self.assertIn("Operações no contrato OpenAPI: 3", a)
        self.assertIn("Rotas prontas: 2", a)
        self.assertIn("Stubs respondendo 501: 1", a)
        self.assertIn("Migrations: 2 (última: `00002_contas`)", a)
        self.assertIn("Roadmap: 2 tarefas feitas de 4 (50%)", a)
        self.assertIn("Go 1.27.5", a)
        self.assertLessEqual(len(a.splitlines()), 80)

    def test_write_e_check_zeram(self):
        self.assertEqual(atualizar_state.main(["--write"], raiz=self.raiz), 0)
        self.assertEqual(atualizar_state.main(["--check"], raiz=self.raiz), 0)

    def test_check_pega_um_stub_novo(self):
        self.assertEqual(atualizar_state.main(["--write"], raiz=self.raiz), 0)
        alvo = self.raiz / "internal" / "httpapi" / "unimplemented.go"
        alvo.write_text(STUBS + "\nfunc (s *Server) GetA(w http.ResponseWriter, r *http.Request) {\n\tnotImplemented(w)\n}\n",
                        encoding="utf-8")
        self.assertEqual(atualizar_state.main(["--check"], raiz=self.raiz), 1)

    def test_check_normaliza_crlf(self):
        self.assertEqual(atualizar_state.main(["--write"], raiz=self.raiz), 0)
        destino = self.raiz / "docs" / "STATE.md"
        destino.write_bytes(destino.read_bytes().replace(b"\n", b"\r\n"))
        self.assertEqual(atualizar_state.main(["--check"], raiz=self.raiz), 0)


if __name__ == "__main__":
    unittest.main()
