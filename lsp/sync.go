package lsp

import (
	"sync"

	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

var (
	openDocuments      = make(map[protocol.DocumentUri]string)
	openDocumentsMutex sync.RWMutex
)

func (e *engine) handleDidOpen(ctx *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	uri := params.TextDocument.URI
	text := params.TextDocument.Text

	log := commonlog.GetLogger("didOpen")
	log.Infof("Document opened: %s (length: %d bytes)", uri, len(text))

	openDocumentsMutex.Lock()
	openDocuments[uri] = text
	openDocumentsMutex.Unlock()

	if e.opts.DiagnosticsEnabled {
		log.Infof("Publishing diagnostics for %s", uri)
		e.publishDiagnostics(ctx, uri, text)
	}

	log.Infof("Handler completed for %s", uri)
	return nil
}

func (e *engine) handleDidChange(ctx *glsp.Context, params *protocol.DidChangeTextDocumentParams) error {
	uri := params.TextDocument.URI

	log := commonlog.GetLogger("didChange")
	log.Infof("Document changed: %s", uri)

	if len(params.ContentChanges) == 0 {
		log.Infof("No content changes provided")
		return nil
	}

	text := params.ContentChanges[len(params.ContentChanges)-1].(protocol.TextDocumentContentChangeEventWhole).Text
	log.Infof("New content length: %d bytes", len(text))

	openDocumentsMutex.Lock()
	openDocuments[uri] = text
	openDocumentsMutex.Unlock()

	if e.opts.DiagnosticsEnabled {
		log.Infof("Publishing diagnostics for %s", uri)
		e.publishDiagnostics(ctx, uri, text)
	}

	log.Infof("Handler completed for %s", uri)
	return nil
}

func (e *engine) handleDidClose(ctx *glsp.Context, params *protocol.DidCloseTextDocumentParams) error {
	uri := params.TextDocument.URI

	log := commonlog.GetLogger("didClose")
	log.Infof("Document closed: %s", uri)

	openDocumentsMutex.Lock()
	delete(openDocuments, uri)
	openDocumentsMutex.Unlock()

	log.Infof("Clearing diagnostics for %s", uri)
	ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, protocol.PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: []protocol.Diagnostic{},
	})

	log.Infof("Handler completed for %s", uri)
	return nil
}

func (e *engine) handleDidSave(ctx *glsp.Context, params *protocol.DidSaveTextDocumentParams) error {
	uri := params.TextDocument.URI

	log := commonlog.GetLogger("didSave")
	log.Infof("Document saved: %s", uri)

	openDocumentsMutex.RLock()
	text, ok := openDocuments[uri]
	openDocumentsMutex.RUnlock()

	if !ok {
		log.Infof("Document not found in open documents: %s", uri)
		return nil
	}

	if e.opts.DiagnosticsEnabled {
		log.Infof("Publishing diagnostics for %s", uri)
		e.publishDiagnostics(ctx, uri, text)
	}

	log.Infof("Handler completed for %s", uri)
	return nil
}

func getDocument(uri protocol.DocumentUri) (string, bool) {
	openDocumentsMutex.RLock()
	defer openDocumentsMutex.RUnlock()
	text, ok := openDocuments[uri]
	return text, ok
}
