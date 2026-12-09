import Form from 'next/form'

export default function Login() {
  return (
    <div>
      <h1>Login</h1>
      <Form action={"/login"}>
        <input id="email-field" name="email-field" type="text" />
        <input id="password-field" name="password-field" type="password" />
      </Form>
    </div>
  );
}
