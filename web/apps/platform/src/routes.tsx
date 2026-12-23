import { Frame } from "@fnb/ui";
import type { RouteObject } from "react-router";
import { text } from "./text.ts";

function Home() {
  return (
    <Frame product={text.product}>
      <h1>{text.title}</h1>
      <p>{text.empty}</p>
    </Frame>
  );
}

export const routes: RouteObject[] = [{ path: "*", element: <Home /> }];
