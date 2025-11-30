import * as path from 'path';
import * as vscode from 'vscode';
import {
    LanguageClient,
    LanguageClientOptions,
    ServerOptions,
    TransportKind
} from 'vscode-languageclient/node';

let client: LanguageClient | undefined;

export function activate(context: vscode.ExtensionContext) {
    const config = vscode.workspace.getConfiguration('c4');
    
    // Get server path from configuration or use default
    let serverPath = config.get<string>('serverPath');
    if (!serverPath) {
        // Default: look for the LSP binary in the workspace
        // You can build it with: go build -o c4-lsp ./examples/lsp
        serverPath = path.join(context.extensionPath, '..', 'lsp', 'c4-lsp');
    }

    const serverOptions: ServerOptions = {
        run: {
            command: serverPath,
            transport: TransportKind.stdio
        },
        debug: {
            command: serverPath,
            transport: TransportKind.stdio
        }
    };

    const clientOptions: LanguageClientOptions = {
        documentSelector: [
            { scheme: 'file', language: 'yaml' },
            { scheme: 'file', language: 'toml' },
            { scheme: 'file', pattern: '**/*.yaml' },
            { scheme: 'file', pattern: '**/*.yml' },
            { scheme: 'file', pattern: '**/*.toml' }
        ],
        synchronize: {
            fileEvents: vscode.workspace.createFileSystemWatcher('**/*.{yaml,yml,toml}')
        },
        outputChannel: vscode.window.createOutputChannel('C4 LSP'),
        traceOutputChannel: vscode.window.createOutputChannel('C4 LSP Trace')
    };

    client = new LanguageClient(
        'c4',
        'C4 Config Language Server',
        serverOptions,
        clientOptions
    );

    // Start the client (also launches the server)
    client.start();

    context.subscriptions.push(
        vscode.commands.registerCommand('c4.restart', async () => {
            if (client) {
                await client.stop();
                await client.start();
                vscode.window.showInformationMessage('C4 LSP restarted');
            }
        })
    );
}

export async function deactivate(): Promise<void> {
    if (client) {
        await client.stop();
    }
}
