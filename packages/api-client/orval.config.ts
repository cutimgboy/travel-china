export default {
  admin: {
    input: {
      target: "../../contracts/openapi/admin-v1.yaml",
      parserOptions: {
        externalRefs: {
          allow: ["./common.yaml"],
        },
      },
    },
    output: {
      target: "src/generated/admin/index.ts",
      schemas: "src/generated/admin/model",
      client: "fetch",
      mode: "split",
      clean: true,
      headers: true,
      override: {
        mutator: {
          path: "./src/request-adapter.ts",
          name: "apiRequest",
        },
      },
    },
  },
  public: {
    input: {
      target: "../../contracts/openapi/public-v1.yaml",
      parserOptions: {
        externalRefs: {
          allow: ["./common.yaml"],
        },
      },
    },
    output: {
      target: "src/generated/public/index.ts",
      schemas: "src/generated/public/model",
      client: "fetch",
      mode: "split",
      clean: true,
      headers: true,
      override: {
        mutator: {
          path: "./src/request-adapter.ts",
          name: "apiRequest",
        },
      },
    },
  },
};
