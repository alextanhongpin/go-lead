import { FileUp } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { api, type ImportResult } from "../api/client";
import { useRefreshLeads } from "../data";
import { guessMapping, IMPORT_FIELDS, type ImportField, type Mapping, parseCsv, toLead } from "../lib/csv";
import { plural } from "../lib/format";
import { useToast } from "../ui";

/** The API takes at most this many leads per request. */
const BATCH = 1000;

type File_ = { name: string; header: string[]; rows: string[][] };

export default function ImportPage() {
  const [file, setFile] = useState<File_ | null>(null);
  const [mapping, setMapping] = useState<Mapping>([]);
  const [sent, setSent] = useState<number | null>(null);
  const [result, setResult] = useState<ImportResult | null>(null);
  const refresh = useRefreshLeads();
  const toast = useToast();

  const read = async (f?: File) => {
    if (!f) return;
    const [header, ...rows] = parseCsv(await f.text());
    if (!header || rows.length === 0) {
      toast("That file has no rows. Export it as CSV with a header line and try again.", "error");
      return;
    }
    setFile({ name: f.name, header, rows });
    setMapping(guessMapping(header));
    setResult(null);
  };

  const run = async () => {
    if (!file) return;
    const total: ImportResult = { created: 0, duplicates: 0, invalid: [] };
    try {
      for (let at = 0; at < file.rows.length; at += BATCH) {
        setSent(at);
        const res = await api.importLeads(file.rows.slice(at, at + BATCH).map((r) => toLead(r, mapping)));
        total.created += res.created;
        total.duplicates += res.duplicates;
        total.invalid.push(...res.invalid.map((r) => ({ ...r, row: r.row + at })));
      }
      setFile(null);
    } catch (e) {
      // Earlier batches are saved; importing the file again skips known emails.
      const saved = total.created ? ` ${plural(total.created, "lead")} were already added.` : "";
      toast(`${(e as Error).message}${saved}`, "error");
    } finally {
      setSent(null);
      if (total.created || total.duplicates || total.invalid.length) setResult(total);
      void refresh();
    }
  };

  const usable = mapping.some((m) => m === "name" || m === "first_name" || m === "email");

  return (
    <>
      <header className="page-head">
        <h1>Import leads</h1>
      </header>

      {result && <Result result={result} />}

      {!file && (
        <label
          className="drop"
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => {
            e.preventDefault();
            void read(e.dataTransfer.files[0]);
          }}
        >
          <FileUp size={32} />
          <b>Choose a CSV file or drop it here</b>
          <span>The first line should name the columns. Emails you already have are skipped.</span>
          <input
            id="import-file"
            type="file"
            accept=".csv,.tsv,.txt,text/csv"
            onChange={(e) => {
              void read(e.target.files?.[0]);
              e.target.value = "";
            }}
          />
        </label>
      )}

      {file && (
        <>
          <p>
            {plural(file.rows.length, "row")} in {file.name}. Check that each column goes to the right place.
          </p>
          <div className="table mapping">
            <table>
              <thead>
                <tr>
                  {file.header.map((h, i) => (
                    <th key={i}>
                      <label>
                        <span>{h || `Column ${i + 1}`}</span>
                        <select
                          id={`map-${i}`}
                          value={mapping[i]}
                          onChange={(e) => {
                            const field = e.target.value as ImportField | "";
                            // A field can come from one column only.
                            setMapping((m) => m.map((x, j) => (j === i ? field : x === field ? "" : x)));
                          }}
                        >
                          <option value="">Skip</option>
                          {IMPORT_FIELDS.map((f) => (
                            <option key={f.id} value={f.id}>
                              {f.label}
                            </option>
                          ))}
                        </select>
                      </label>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {file.rows.slice(0, 5).map((row, r) => (
                  <tr key={r}>
                    {file.header.map((_, i) => (
                      <td key={i} className={mapping[i] ? "" : "skipped"}>
                        {row[i]}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {!usable && (
            <p className="form-error" role="alert">
              Match at least one column to Name or Email.
            </p>
          )}
          <div className="actions">
            <button type="button" className="primary" disabled={!usable || sent !== null} onClick={run}>
              {sent === null ? `Import ${plural(file.rows.length, "row")}` : `Importing, ${sent.toLocaleString("en")} done`}
            </button>
            <button type="button" className="quiet" disabled={sent !== null} onClick={() => setFile(null)}>
              Choose another file
            </button>
          </div>
        </>
      )}
    </>
  );
}

function Result({ result }: { result: ImportResult }) {
  return (
    <section className="result" role="status">
      <h2>{plural(result.created, "lead")} added</h2>
      <p>
        {plural(result.duplicates, "duplicate")} skipped, {plural(result.invalid.length, "row")} rejected.{" "}
        <Link to="/leads?source=import&sort=score">See imported leads</Link>
      </p>
      {result.invalid.length > 0 && (
        <ul>
          {result.invalid.slice(0, 20).map((r) => (
            <li key={r.row}>
              {/* +2: rows count from zero here, and line 1 is the header. */}
              Line {r.row + 2}: {r.message}
            </li>
          ))}
          {result.invalid.length > 20 && <li>And {result.invalid.length - 20} more</li>}
        </ul>
      )}
    </section>
  );
}
