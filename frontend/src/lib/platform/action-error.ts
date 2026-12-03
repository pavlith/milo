const androidBindingError = "Binding call failed: Bound method returned an error: ";

// Android flattens a Go RuntimeError into the JavaScriptInterface envelope.
export function actionErrorMessage(error: unknown): string | undefined {
    if (!(error instanceof Error)) return;
    if (error.name === "RuntimeError") return error.message;
    if (error.name === "Error" && error.message.startsWith(androidBindingError)) {
        return error.message.slice(androidBindingError.length);
    }
}
