
export type Contact = {
  id: number;
  name: string;
  email: string;
  phone: string;
  company: string;
};

const API_URL = "http://localhost:8080/api/v1";


async function request<T>(
  endpoint: string,
  options?: RequestInit
): Promise<T> {
  const response = await fetch(`${API_URL}${endpoint}`, {
    headers: {
      "Content-Type": "application/json",
      ...options?.headers,
    },
    ...options,
  });

  if (!response.ok) {
    throw new Error(`Ошибка сервера: ${response.status}`);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json();
}

// GET — получить все контакты
export function getContacts() {
  return request<Contact[]>("/contacts");
}

// POST — добавить контакт
export function createContact(contact: Omit<Contact, "id">) {
  return request<Contact>("/contacts", {
    method: "POST",
    body: JSON.stringify(contact),
  });
}

// PUT — изменить контакт
export function updateContact(
  id: number,
  contact: Omit<Contact, "id">
) {
  return request<Contact>(`/contacts/${id}`, {
    method: "PUT",
    body: JSON.stringify(contact),
  });
}

// DELETE — удалить контакт
export function deleteContact(id: number) {
  return request<void>(`/contacts/${id}`, {
    method: "DELETE",
  });
}
