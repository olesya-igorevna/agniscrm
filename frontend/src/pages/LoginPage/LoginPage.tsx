
import { useState, type FormEvent } from "react";
import "./LoginPage.css";

type LoginPageProps = {
  onLogin: (email: string, password: string) => void;
};

function LoginPage({ onLogin }: LoginPageProps) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError("");

    if (!email.trim() || !password.trim()) {
      setError("Заполни все поля");
      return;
    }

    onLogin(email.trim(), password);
  };

  return (
    <div className="login-page">
      <form className="login-card" onSubmit={handleSubmit}>
        <h1>AgnisCRM</h1>
        <p className="login-subtitle">Войди в свой аккаунт</p>

        <label htmlFor="email">Электронная почта</label>
        <input
          id="email"
          type="email"
          placeholder="example@mail.com"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
        />

        <label htmlFor="password">Пароль</label>
        <input
          id="password"
          type="password"
          placeholder="Введи пароль"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
        />

        {error && <p className="login-error">{error}</p>}

        <button type="submit" className="login-button">
          Войти
        </button>
      </form>
    </div>
  );
}

export default LoginPage;
