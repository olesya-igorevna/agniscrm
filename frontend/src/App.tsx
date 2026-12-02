import "./App.css";
import ContactsPage from "./pages/ContactsPage/ContactsPage";

function App() {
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
