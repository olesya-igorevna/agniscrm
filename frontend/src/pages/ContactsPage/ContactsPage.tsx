import { useState, useEffect, type FormEvent } from "react";
import {
  getContacts,
  createContact,
  updateContact,
  deleteContact as deleteContactApi,
  type Contact,
} from "../../api/contactsApi";
import "./ContactsPage.css";



type FormErrors = {
  name?: string;
  email?: string;
  phone?: string;
  contactMethod?: string;
};


function validateEmail(email: string): boolean {
  const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailPattern.test(email);
}

function validatePhone(phone: string): boolean {
  const phonePattern = /^\+?[0-9\s()-]+$/;
  const digits = phone.replace(/\D/g, "");

  return phonePattern.test(phone) && digits.length >= 10 && digits.length <= 15;
}

function ContactsPage() {
  const [contacts, setContacts] = useState<Contact[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [editingContact, setEditingContact] = useState<Contact | null>(null);

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [company, setCompany] = useState("");

  const [errors, setErrors] = useState<FormErrors>({});

  useEffect(() => {
    async function loadContacts() {
      try {
        const data = await getContacts();
        setContacts(data);
      } catch (err) {
        setError(
          err instanceof Error
            ? err.message
            : "Не удалось загрузить контакты"
        );
      } finally {
        setLoading(false);
      }
    }

    loadContacts();
  }, []);

  const filteredContacts = contacts.filter((contact) => {
    const query = search.toLowerCase();

    return (
      contact.name.toLowerCase().includes(query) ||
      contact.email.toLowerCase().includes(query)
    );
  });

  function validateForm(): boolean {
    const newErrors: FormErrors = {};

    if (!name.trim()) {
      newErrors.name = "Введите имя контакта";
    }

    if (email.trim() && !validateEmail(email.trim())) {
      newErrors.email = "Введите корректный email, например name@mail.com";
    }

    if (phone.trim() && !validatePhone(phone.trim())) {
      newErrors.phone = "Проверьте номер телефона. Нужно от 10 до 15 цифр";
    }

    if (!email.trim() && !phone.trim()) {
      newErrors.contactMethod = "Укажите email или номер телефона";
    }

    setErrors(newErrors);

    return Object.keys(newErrors).length === 0;
  }

  
  async function addContact(event: FormEvent<HTMLFormElement>) {
  event.preventDefault();

  if (!validateForm()) {
    return;
  }

  const contactData = {
    name: name.trim(),
    email: email.trim(),
    phone: phone.trim(),
    company: company.trim(),
  };

  try {
    if (editingContact) {
      await updateContact(editingContact.id, contactData);

      const updatedContact = {
        ...editingContact,
        ...contactData,
      };

      setContacts((prev) =>
        prev.map((contact) =>
          contact.id === editingContact.id
            ? updatedContact
            : contact
        )
      );
    } else {
      const createdContact = await createContact(contactData);

      setContacts((prev) => [...prev, createdContact]);
    }

    setName("");
    setEmail("");
    setPhone("");
    setCompany("");
    setErrors({});
    setEditingContact(null);
    setError(null);
    setShowForm(false);

  } catch (err) {
    setError(
      err instanceof Error
        ? err.message
        : "Не удалось сохранить контакт"
    );
  }
}


  
  async function deleteContact(id: number) {
    try {
      await deleteContactApi(id);

      setContacts((prev) =>
        prev.filter((contact) => contact.id !== id)
      );

      setError(null);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Не удалось удалить контакт"
      );
    }
  }


  function closeForm() {
  setShowForm(false);
  setEditingContact(null);
  setName("");
  setEmail("");
  setPhone("");
  setCompany("");
  setErrors({});
}
  function startAdding() {
  setEditingContact(null);
  setName("");
  setEmail("");
  setPhone("");
  setCompany("");
  setErrors({});
  setError(null);
  setShowForm(true);
}

  function startEditing(contact: Contact) {
  setEditingContact(contact);

  setName(contact.name);
  setEmail(contact.email);
  setPhone(contact.phone);
  setCompany(contact.company);

  setErrors({});
  setError(null);
  setShowForm(true);
}

  return (
    <section className="contacts-page">
      <div className="contacts-heading">
        <div>
          <h1>Контакты</h1>
          <p>Управляйте контактами ваших клиентов</p>
        </div>

        <button
          className="add-contact-button"
          onClick={startAdding}
        >
          + Добавить контакт
        </button>
      </div>

      <div className="contacts-toolbar">
        <input
          className="search-input"
          type="text"
          placeholder="Поиск по имени или email..."
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />

        <span className="contacts-count">
          Всего контактов: {contacts.length}
        </span>
      </div>

      {showForm && (
        <form className="contact-form" onSubmit={addContact} noValidate>
          <h2> {editingContact ? "Редактировать контакт" : "Новый контакт"}</h2>
          <div className="form-field">
            <label htmlFor="contact-name">Имя и фамилия</label>
            <input
              id="contact-name"
              className={errors.name ? "input-error" : ""}
              placeholder="Например, Анна Иванова"
              value={name}
              onChange={(event) => {
                setName(event.target.value);
                if (errors.name) {
                  setErrors((prev) => ({ ...prev, name: undefined }));
                }
              }}
            />
            {errors.name && (
              <p className="error-message">{errors.name}</p>
            )}
          </div>

          <div className="form-field">
            <label htmlFor="contact-email">Email</label>
            <input
              id="contact-email"
              type="email"
              className={errors.email ? "input-error" : ""}
              placeholder="name@mail.com"
              value={email}
              onChange={(event) => {
                const value = event.target.value;
                setEmail(value);

                if (errors.email || errors.contactMethod) {
                  setErrors((prev) => ({
                    ...prev,
                    email: value.trim() && !validateEmail(value.trim())
                      ? "Введите корректный email"
                      : undefined,
                    contactMethod:
                      value.trim() || phone.trim()
                        ? undefined
                        : prev.contactMethod,
                  }));
                }
              }}
            />
            {errors.email && (
              <p className="error-message">{errors.email}</p>
            )}
          </div>

          <div className="form-field">
            <label htmlFor="contact-phone">Телефон</label>
            <input
              id="contact-phone"
              type="tel"
              className={errors.phone ? "input-error" : ""}
              placeholder="+7 900 123-45-67"
              value={phone}
              onChange={(event) => {
                const value = event.target.value;
                setPhone(value);

                if (errors.phone || errors.contactMethod) {
                  setErrors((prev) => ({
                    ...prev,
                    phone: value.trim() && !validatePhone(value.trim())
                      ? "Проверьте номер телефона"
                      : undefined,
                    contactMethod:
                      value.trim() || email.trim()
                        ? undefined
                        : prev.contactMethod,
                  }));
                }
              }}
            />
            {errors.phone && (
              <p className="error-message">{errors.phone}</p>
            )}
            {errors.contactMethod && (
              <p className="error-message">{errors.contactMethod}</p>
            )}
          </div>

          <div className="form-field">
            <label htmlFor="contact-company">Компания</label>
            <input
              id="contact-company"
              placeholder="Название компании"
              value={company}
              onChange={(event) => setCompany(event.target.value)}
            />
          </div>

          <div className="form-actions">
            <button type="submit" className="add-contact-button">
              {editingContact ? "Сохранить изменения" : "Добавить контакт"}
            </button>

            <button
              type="button"
              className="cancel-button"
              onClick={closeForm}
            >
              Отмена
            </button>
          </div>
        </form>
      )}
      {loading && <p>Загрузка контактов...</p>}
      {error && <p className="error-message">{error}</p>}
      <div className="contacts-table-wrapper">
        <table className="contacts-table">
          <thead>
            <tr>
              <th>Имя</th>
              <th>Email</th>
              <th>Телефон</th>
              <th>Компания</th>
              <th>Действия</th>
            </tr>
          </thead>

      <tbody>
      {filteredContacts.map((contact) => (
        <tr key={contact.id}>
          <td className="contact-name">{contact.name}</td>
          <td>{contact.email || "—"}</td>
          <td>{contact.phone || "—"}</td>
          <td>{contact.company || "—"}</td>
          <td>
            <button
              className="edit-button"
              onClick={() => startEditing(contact)}
            >
              Редактировать
            </button>

            <button
              className="delete-button"
              onClick={() => deleteContact(contact.id)}
            >
              Удалить
            </button>
          </td>
        </tr>
      ))}

      {filteredContacts.length === 0 && (
        <tr>
          <td colSpan={5} className="empty-message">
            Контакты не найдены
          </td>
        </tr>
      )}
      </tbody>
        </table>
      </div>
    </section>
  );
}

export default ContactsPage;
