# Public Endpoints

POST /auth/login
Request Body {
  email: "nandosalas@ibm.com",
  password: "password",
}
Error Response {
  email: "email is required",
  password: "password is required",
  message: "invalid credentials"
}
Response Body {
  accessToken: "someSecretToken",
}


Note: This shouldn't be done in prod
POST /auth/forgot-password
Request Body {
  email: "nandosalas@ibm.com"
  newPassword: "newPassword",
}


# Protected Endpoints

Required Role: Any, must be authenticated
POST /auth/password-reset
Request Body {
  currentPassword: "yourPassword",
  newPassword: "newPassword",
}
Error Response {
  currentPassword: "current password is invalid",
  newPassword: "must be 8 to 16 and be alphanumeric",
  newPassword: "new Password must be different than the current one",
}


Note: Admin can only update Executives' emails
Required Role: Executive, Admin
PATCH /users/${id}
Request Body {
  email: "nandosalas@ibm.com",
}
Error Response {
  email: "email is required",
  email: "email is already in use",
  email: "must provide a valid email",
}


Note: Admin can only create Executives
Required Role: CSR, Executive, Admin
POST /users
Request Body {
  email: "nandosalas@ibm.com",
  firstName: "Fernando",
  lastName: "Cano",
  role: "Executive",
}
Error Response {
  email: "email is required",
  email: "email is already in use",
  email: "must provide a valid email",
  firstName: "must provide first name",
  email: "must provide last name",
  role: "must provide role",
  message: "not authorized",
}


Required Role: CSR, Executive
POST /accounts
Request Body {
  email: "nandosalas@ibm.com"
  type: "CHECKING_INTERNAL"
}
Error Response {
  email: "email is required"
  email: "must provide a valid email",
  type: "type is required"
}


Required Role: Executive
POST /account/${id}/aprove
POST /account/${id}/reject
POST /account/${id}/block
POST /account/${id}/unblock
POST /account/${id}/close


Required Role: Admin
POST /account/${id}/freeze
POST /account/${id}/unfreeze


Required Role: Admin
POST /securitytoken
DELETE /securitytoken/${token}