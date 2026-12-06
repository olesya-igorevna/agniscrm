
export type Contact = {
  id: number;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  telegram?: string;
  company_id: number | null;
  owner_id?: number;
  tags?: string[];
  comment?: string;
};

export type ContactsResponse = {
  items: Contact[];
  total: number;
};

export type ContactPayload = {
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  telegram: string;
  company_id: number | null;
  owner_id: number;
  tags: string[];
  comment: string;
};

export type ApiValidationDetail = {
  field: string;
  message: string;
};

export class ApiError extends Error {
  details: ApiValidationDetail[];

  constructor(message: string, details: ApiValidationDetail[] = []) {
    super(message);
    this.name = "ApiError";
    this.details = details;
  }
}

const API_URL = (
  import.meta.env.VITE_API_URL || "http://localhost:8080/api/v1"
).replace(/\/$/, "");

async function request<T>(
  endpoint: string,
  options?: RequestInit
): Promise<T> {
  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...options?.headers,
    },
  });

  if (response.status === 204) {
    return undefined as T;
  }

  const data = await response.json().catch(() => null);

  if (!response.ok) {
    throw new ApiError(
      data?.error?.message || `Ошибка сервера: ${response.status}`,
      data?.error?.details || []
    );
  }

  return data as T;
}

// Получить контакты
export function getContacts() {
  return request<ContactsResponse>("/contacts");
}

// Создать контакт
export function createContact(contact: ContactPayload) {
  return request<Contact>("/contacts", {
    method: "POST",
    body: JSON.stringify(contact),
  });
}

// Изменить контакт
export function updateContact(id: number, contact: ContactPayload) {
  return request<Contact>(`/contacts/${id}/update`, {
    method: "POST",
    body: JSON.stringify(contact),
  });
}

// Удалить контакт
export function deleteContact(id: number) {
  return request<{ id: number; deleted: boolean }>(
    `/contacts/${id}/delete`,
    {
      method: "POST",
    }
  );
}
