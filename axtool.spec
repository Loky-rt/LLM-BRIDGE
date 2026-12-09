extenders:
  - name: service_mcp
    version: 0.2.0
    type: service
    description: "LLM Bridge — Chat with AI inside Adaptix to interact with agents via tool use"
    author: DarksBlack
    min_server_version: "v2.0"
    source: .
    build:
      - go build -buildmode=plugin -o service_mcp.so .
    release:
      globs:
        - "*.so"
        - "ax_config.axs"
        - "config.yaml"
