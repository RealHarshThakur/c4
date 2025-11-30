package lsp

import (
	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
	"github.com/tliron/glsp/server"
)

type engine struct {
	registry *schemaRegistry
	opts     Options
	handler  protocol.Handler
}

func newEngine(schemas map[string]*Schema, opts Options) *engine {
	e := &engine{
		registry: newSchemaRegistry(schemas),
		opts:     opts,
	}
	e.handler = *e.buildHandler()
	return e
}

func (e *engine) run() error {
	log := commonlog.GetLogger("engine")
	log.Infof("Creating server with name: %s", e.opts.Name)
	srv := server.NewServer(&e.handler, e.opts.Name, true)
	log.Infof("Server created, listening on stdio...")
	err := srv.RunStdio()
	log.Infof("Server stopped: %v", err)
	return err
}

func (e *engine) buildHandler() *protocol.Handler {
	h := &protocol.Handler{
		Initialize: e.handleInitialize,
		Shutdown:   e.handleShutdown,
	}

	h.TextDocumentDidOpen = e.handleDidOpen
	h.TextDocumentDidChange = e.handleDidChange
	h.TextDocumentDidClose = e.handleDidClose
	h.TextDocumentDidSave = e.handleDidSave

	if e.opts.HoverEnabled {
		h.TextDocumentHover = e.handleHover
	}

	if e.opts.CompletionEnabled {
		h.TextDocumentCompletion = e.handleCompletion
	}

	return h
}

func (e *engine) handleInitialize(ctx *glsp.Context, params *protocol.InitializeParams) (any, error) {
	log := commonlog.GetLogger("initialize")
	log.Infof("Client process ID: %v", params.ProcessID)
	log.Infof("Client capabilities - TextDocument sync, Completion, Hover")

	capabilities := protocol.ServerCapabilities{
		TextDocumentSync: protocol.TextDocumentSyncKindFull,
	}

	if e.opts.HoverEnabled {
		capabilities.HoverProvider = true
	}

	if e.opts.CompletionEnabled {
		capabilities.CompletionProvider = &protocol.CompletionOptions{
			TriggerCharacters: []string{":", " ", "\n", "="},
		}
	}

	result := protocol.InitializeResult{
		Capabilities: capabilities,
		ServerInfo: &protocol.InitializeResultServerInfo{
			Name:    e.opts.Name,
			Version: &e.opts.Version,
		},
	}

	log.Infof("Initialization complete, returning capabilities")
	return result, nil
}

func (e *engine) handleShutdown(ctx *glsp.Context) error {
	log := commonlog.GetLogger("shutdown")
	log.Infof("Server shutdown requested")
	return nil
}

// getSchemaForDocument detects which schema should be used for a document
// based on a comment at the top of the file.
func (e *engine) getSchemaForDocument(text string, format documentFormat) *Schema {
	key := detectSchemaKey(text, format, e.opts.SchemaKeyPrefix)
	if key == "" {
		return nil
	}
	return e.registry.getSchemaByKey(key)
}
