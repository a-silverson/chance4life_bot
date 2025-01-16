// generate  from request: to  /login path
import React, { useState } from 'react';


interface LoginResponse {
    // Define the expected structure of the response data here
    // For example:
    // success: boolean;
    // token?: string;
    // message?: string;
}

export async function HandleSubmit(email: string, password: string): Promise<LoginResponse> {
    const response = await fetch('http://localhost:8080/api/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ email, password }),
    });
    const data: LoginResponse = await response.json();
    return data;
};
