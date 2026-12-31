import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { api, session } from "../api/client";
import { Field } from "../ui";

export function AuthPage({ onSignedIn }: { onSignedIn: () => void }) {
  const [mode, setMode] = useState<"login" | "signup">("login");
  const signup = mode === "signup";
  const enter = useMutation({
    mutationFn: async (f: { username: string; email: string; password: string }) =>
      signup ? (await api.signup(f)).token : api.login(f),
    onSuccess: (token) => {
      session.start(token.access_token);
      onSignedIn();
    },
  });

  return (
    <div className="auth">
      <div className="auth-art" aria-hidden="true">
        <Soundings />
      </div>
      <main>
        <p className="brand">
          <img src="/icon.svg" alt="" width="32" height="32" />
          Leadline
        </p>
        <h1>{signup ? "Create your account" : "Sign in"}</h1>
        <p>Capture leads, see which ones are worth your time, and never miss a follow-up.</p>
        <form
          key={mode}
          className="fields one"
          onSubmit={(e) => {
            e.preventDefault();
            enter.mutate(Object.fromEntries(new FormData(e.currentTarget)) as { username: string; email: string; password: string });
          }}
        >
          {signup && (
            <Field label="Name">
              <input id="username" name="username" required maxLength={32} autoComplete="username" autoFocus />
            </Field>
          )}
          <Field label="Email">
            <input id="email" name="email" type="email" required autoComplete="email" autoFocus={!signup} />
          </Field>
          <Field label="Password" hint={signup ? "At least 8 characters." : undefined}>
            <input
              id="password"
              name="password"
              type="password"
              required
              minLength={signup ? 8 : undefined}
              maxLength={72}
              autoComplete={signup ? "new-password" : "current-password"}
            />
          </Field>
          {enter.error && (
            <p className="form-error" role="alert">
              {enter.error.message}
            </p>
          )}
          <button type="submit" className="primary" disabled={enter.isPending}>
            {signup ? "Create account" : "Sign in"}
          </button>
        </form>
        <button
          type="button"
          className="link"
          onClick={() => {
            enter.reset();
            setMode(signup ? "login" : "signup");
          }}
        >
          {signup ? "I already have an account" : "Create an account"}
        </button>
      </main>
    </div>
  );
}

/** A patch of nautical chart: depth contours, soundings, and a line being dropped. */
function Soundings() {
  const depths = [
    [90, 120, 4], [210, 80, 7], [290, 160, 6], [470, 90, 9], [120, 260, 11], [270, 240, 14], [430, 270, 13], [540, 210, 10],
    [80, 420, 18], [220, 400, 23], [390, 420, 26], [530, 390, 21], [150, 560, 31], [285, 590, 38], [480, 560, 35], [90, 700, 42], [260, 720, 47], [430, 710, 51], [550, 680, 44],
  ];
  return (
    <svg viewBox="0 0 600 800" preserveAspectRatio="xMidYMid slice">
      <rect width="600" height="800" className="d1" />
      <path className="d2" d="M0 190C90 150 160 215 270 190S430 215 600 150V800H0Z" />
      <path className="d3" d="M0 350C110 300 190 345 300 330S480 350 600 300V800H0Z" />
      <path className="d4" d="M0 510C120 460 220 500 330 480S480 500 600 450V800H0Z" />
      <path className="land" d="M0 0H600V34C540 62 500 30 430 44S300 78 220 46 80 66 0 40Z" />
      <g className="numbers">
        {depths.map(([x, y, n]) => (
          <text key={`${x}-${y}`} x={x} y={y} className={n! > 30 ? "deep" : undefined}>
            {n}
          </text>
        ))}
      </g>
      <path className="line" d="M345 44V600" />
      <path className="marks" d="M345 140h16M345 230h-16M345 320h16M345 410h-16M345 500h16" />
      <path className="weight" d="M336 598h18l8 46h-34Z" />
    </svg>
  );
}
