import { Component, type ErrorInfo, type ReactNode } from "react";
import { Main } from "@/components/ui/Main";

/** Shows a message for people in place of its children when rendering them throws. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false };

  static getDerivedStateFromError(): { failed: boolean } {
    return { failed: true };
  }

  override componentDidCatch(error: unknown, info: ErrorInfo): void {
    console.error(error, info.componentStack);
  }

  override render(): ReactNode {
    if (this.state.failed) {
      return (
        <Main>
          <p className="text-error">Something went wrong on this page. Reload it; the browser console has the details.</p>
        </Main>
      );
    }
    return this.props.children;
  }
}
