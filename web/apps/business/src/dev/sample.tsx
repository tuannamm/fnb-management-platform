import { send } from "@fnb/api";
import { Button, Frame } from "@fnb/ui";
import { useState } from "react";

/** A small form that sends data. It tries out the shared parts before real screens exist. */
export function Component() {
  const [name, setName] = useState("");
  const [state, setState] = useState("Chưa lưu");
  async function save() {
    const saved = await send("/api/v1/sample", { method: "POST", body: JSON.stringify({ name }) }).then((answer) => answer.ok, () => false);
    setState(saved ? "Đã lưu" : "Chưa lưu được");
  }
  return (
    <Frame product="F&B PRO" context="Trang thử">
      <h1>Trang thử thành phần</h1>
      <label className="field">
        Tên món
        <input value={name} onChange={(e) => setName(e.target.value)} />
      </label>
      <Button sends onClick={save}>Lưu món</Button>
      <p role="status">{state}</p>
    </Frame>
  );
}
