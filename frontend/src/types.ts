export type Play = {
  Title: string;
  Pages: Page[];
};

export type Page = {
  Title: string;
  Components: Component[];
};

export type ComponentType = "RichText" | "Image" | "Gallery";

// TODO make this a discriminated union?
export type Component = {
  Type: ComponentType;
  Content?: string;
  Path?: string;
  Images?: Component[];
};
