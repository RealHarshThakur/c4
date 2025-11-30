# C4 VS Code Extension

Language server extension for configuration files with schema validation.

## Development

### Prerequisites

1. Build the LSP server:
   ```bash
   cd ..
   go build -o examples/lsp/c4-lsp ./examples/lsp
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

### Debugging

1. Open this folder (`vscode-extension`) in VS Code
2. Press `F5` to launch the Extension Development Host
3. Open a YAML/TOML file in the new window to test the extension

### Configuration

- `c4.serverPath`: Path to the LSP server binary (defaults to `../examples/lsp/c4-lsp`)
- `c4.trace.server`: Enable LSP trace logging (`off`, `messages`, `verbose`)
