declare module "webpack" {
  export type LoaderContext<Options> = Record<string, unknown> & {
    getOptions(): Options;
  };
}
