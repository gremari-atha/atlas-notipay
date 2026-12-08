import type { ReactNode } from "react"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

// One DOM record per object. On narrow screens cells become labelled items,
// keeping links, state and keyboard order identical to the desktop table.
export function RecordTable({ label, columns, rows }: {
  label: string
  columns: string[]
  rows: { id: string; cells: ReactNode[] }[]
}) {
  return <div className="record-table rounded-xl border bg-card">
    <Table aria-label={label}>
      <TableHeader><TableRow>{columns.map(column => <TableHead key={column} scope="col">{column}</TableHead>)}</TableRow></TableHeader>
      <TableBody>{rows.map(row => <TableRow key={row.id}>{row.cells.map((cell, index) => <TableCell key={columns[index]} data-label={columns[index]}>{cell}</TableCell>)}</TableRow>)}</TableBody>
    </Table>
  </div>
}
