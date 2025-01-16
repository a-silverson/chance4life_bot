"use client";

import React from "react";
import {Form, Input, Select, SelectItem, Checkbox, Button} from "@nextui-org/react";
import {HandleSubmit} from "../data/data";

export default function LoginForm() {
  const [password, setPassword] = React.useState("");
  const [submitted, setSubmitted] = React.useState<{ [key: string]: FormDataEntryValue } | null>(null);
  const [errors, setErrors] = React.useState<Errors>({ password: "", name: "", terms: "" });

  // Real-time password validation
  interface Errors {
    [key: string]: string;
    password: string ;
    name: string;
  }

  const getPasswordError = (value: string): string | null => {
    if (value.length < 4) {
      return "Password must be 4 characters or more";
    }

    return null;
  };

  interface FormData {
    [key: string]: FormDataEntryValue;
    name: string;
    password: string;
  }

  const onSubmit = (e: React.FormEvent<HTMLFormElement>): void => {
    e.preventDefault();
    const data = Object.fromEntries(new FormData(e.currentTarget)) as unknown as FormData;
 
    // Custom validation checks
    const newErrors: Errors = { password: "", name: "", terms: "" };

    // Password validation
    const passwordError = getPasswordError(data.password as string);

    if (passwordError) {
      newErrors.password = passwordError;
    }

    // Clear errors and submit
    setErrors({ password: "", name: "", terms: "" });
    setSubmitted(data);
    HandleSubmit(data.name as string, data.password as string);
    console.log(data);
  };

  return (
    <Form
      className="w-full justify-center items-center w-full space-y-4"
      validationBehavior="native"
      validationErrors={errors}
      onReset={() => setSubmitted(null)}
      onSubmit={onSubmit}
    >
      <div className="flex flex-col gap-4 max-w-md">
        <Input
          isRequired
          errorMessage={({validationDetails}) => {
            if (validationDetails.valueMissing) {
              return "Please enter your name";
            }

            return errors.name;
          }}
          label="Name"
          labelPlacement="outside"
          name="name"
          placeholder="Enter your name"
        />

        {/* <Input
          isRequired
          errorMessage={({validationDetails}) => {
            if (validationDetails.valueMissing) {
              return "Please enter your email";
            }
            if (validationDetails.typeMismatch) {
              return "Please enter a valid email address";
            }
          }}
          label="Email"
          labelPlacement="outside"
          name="email"
          placeholder="Enter your email"
          type="email"
        /> */}

        <Input
          isRequired
          errorMessage={getPasswordError(password)}
          isInvalid={getPasswordError(password) !== null}
          label="Password"
          labelPlacement="outside"
          name="password"
          placeholder="Enter your password"
          type="password"
          value={password}
          onValueChange={setPassword}
        />


        {errors.terms && <span className="text-danger text-small">{errors.terms}</span>}

        <div className="flex gap-4">
          <Button className="w-full" color="primary" type="submit">
            Submit
          </Button>
          <Button type="reset" variant="bordered">
            Reset
          </Button>
        </div>
      </div>

      {submitted && (
        <div className="text-small text-default-500 mt-4">
          Submitted data: <pre>{JSON.stringify(submitted, null, 2)}</pre>
        </div>
      )}
    </Form>
  );
}

