import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Minus, Plus } from "lucide-react";
import { btn, btnPrimary, inputBase } from "../lib/ui";
import { Modal } from "./Modal";

export function TableDialog({
  initial,
  editing,
  onCancel,
  onConfirm,
}: {
  initial: string[][];
  editing: boolean;
  onCancel: () => void;
  onConfirm: (rows: string[][]) => void;
}) {
  const { t } = useTranslation();
  const [rows, setRows] = useState<string[][]>(() =>
    initial.length > 0 ? initial.map((r) => [...r]) : [["", "", ""], ["", "", ""]]
  );

  const width = Math.max(1, ...rows.map((r) => r.length));
  const grid = rows.map((r) => {
    const next = [...r];
    while (next.length < width) next.push("");
    return next;
  });

  const setCell = (r: number, c: number, value: string) => {
    setRows(grid.map((row, ri) => row.map((cell, ci) => (ri === r && ci === c ? value : cell))));
  };
  const addRow = () => setRows([...grid, new Array(width).fill("")]);
  const removeRow = () => {
    if (grid.length <= 1) return;
    setRows(grid.slice(0, -1));
  };
  const addColumn = () => setRows(grid.map((row) => [...row, ""]));
  const removeColumn = () => {
    if (width <= 1) return;
    setRows(grid.map((row) => row.slice(0, -1)));
  };

  return (
    <Modal title={t(editing ? "table.editTitle" : "table.insertTitle")} onClose={onCancel} width={760}>
      <p className="text-[12px] leading-relaxed text-muted">{t("table.desc")}</p>
      <div className="mt-3 max-h-[420px] overflow-auto rounded-lg border border-line">
        <table className="w-full border-collapse">
          <tbody>
            {grid.map((row, ri) => (
              <tr key={ri} className={ri === 0 ? "bg-code/60" : ""}>
                {row.map((cell, ci) => (
                  <td key={ci} className="border border-line p-0">
                    <input
                      value={cell}
                      onChange={(e) => setCell(ri, ci, e.target.value)}
                      placeholder={ri === 0 ? t("table.headerPlaceholder", { n: ci + 1 }) : ""}
                      className={`${inputBase} w-full rounded-none border-0 bg-transparent focus:ring-1 ${
                        ri === 0 ? "font-medium" : ""
                      }`}
                    />
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="mt-3 flex flex-wrap items-center gap-1.5">
        <button type="button" className={`${btn} px-2 py-1 text-[12px]`} onClick={addRow}>
          <Plus size={13} />
          {t("table.addRow")}
        </button>
        <button
          type="button"
          className={`${btn} px-2 py-1 text-[12px]`}
          onClick={removeRow}
          disabled={grid.length <= 1}
        >
          <Minus size={13} />
          {t("table.removeRow")}
        </button>
        <button type="button" className={`${btn} px-2 py-1 text-[12px]`} onClick={addColumn}>
          <Plus size={13} />
          {t("table.addColumn")}
        </button>
        <button
          type="button"
          className={`${btn} px-2 py-1 text-[12px]`}
          onClick={removeColumn}
          disabled={width <= 1}
        >
          <Minus size={13} />
          {t("table.removeColumn")}
        </button>
      </div>
      <div className="mt-4 flex justify-end gap-2">
        <button type="button" className={btn} onClick={onCancel}>
          {t("common.cancel")}
        </button>
        <button
          type="button"
          className={btnPrimary}
          onClick={() => onConfirm(grid.map((row) => row.map((c) => c.trim())))}
        >
          {t(editing ? "table.save" : "table.insert")}
        </button>
      </div>
    </Modal>
  );
}
