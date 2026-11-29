import { Component, type ErrorInfo, type ReactNode } from "react";
import { ErrorState } from "./StateViews";

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
}

export class ErrorBoundary extends Component<Props, State> {
  override state: State = { hasError: false };

  static getDerivedStateFromError(): State {
    return { hasError: true };
  }

  override componentDidCatch(_error: Error, _info: ErrorInfo): void {
    // Sem log de dados sensíveis no console em produção.
  }

  override render(): ReactNode {
    if (this.state.hasError) {
      return (
        <div className="mx-auto max-w-lg p-6">
          <ErrorState
            title="Algo deu errado ao exibir esta tela"
            message="Ocorreu um erro inesperado na interface. Tente recarregar a página."
            onRetry={() => window.location.reload()}
          />
        </div>
      );
    }
    return this.props.children;
  }
}
