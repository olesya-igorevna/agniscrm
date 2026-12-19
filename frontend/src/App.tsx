
import { useState } from "react";
import "./App.css";
import ContactsPage from "./pages/ContactsPage/ContactsPage";
import LoginPage from "./pages/LoginPage/LoginPage";

function App() {
  const [isLoggedIn, setIsLoggedIn] = useState(false);

  const handleLogin = (email: string, password: string) => {
    // Временно переключаем экран.
    // Настоящую проверку подключим через backend API.
    if (email && password) {
      setIsLoggedIn(true);
    }
  };

  if (!isLoggedIn) {
    return <LoginPage onLogin={handleLogin} />;
  }

  return (
    <div className="app">
      <aside className="sidebar">
        <h2 className="logo">AgnisCRM</h2>

        <nav>
          <a className="nav-link active" href="#">
            Контакты
          </a>
          <a className="nav-link" href="#">
            Компании
          </a>
          <a className="nav-link" href="#">
            Сделки
          </a>
          <a className="nav-link" href="#">
            Задачи
          </a>
        </nav>
      </aside>

      <main className="main">
        <header className="topbar">
          <span>CRM / Контакты</span>
          <span>Мой профиль</span>
        </header>

        <ContactsPage />
      </main>
    </div>
  );
}

export default App;
