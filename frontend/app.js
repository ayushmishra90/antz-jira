const BASE_URL = "http://localhost:8080";

let token = localStorage.getItem("token") || "";

// ---------------- LOGIN ----------------

async function login() {

    const email = document.getElementById("email").value;

    const password = document.getElementById("password").value;

    const response = await fetch(`${BASE_URL}/auth/login`, {

        method: "POST",

        headers: {
            "Content-Type": "application/json"
        },

        body: JSON.stringify({
            email,
            password
        })

    });

    const data = await response.json();

    if (response.ok) {

        token = data.access;

        localStorage.setItem("token", token);

        alert("Login Successful");

        loadTickets();

    } else {

        alert(data.error);

    }

}

// ---------------- CREATE TICKET ----------------

async function createTicket() {

    const title = document.getElementById("title").value;

    const description = document.getElementById("description").value;

    const response = await fetch(`${BASE_URL}/tickets`, {

        method: "POST",

        headers: {

            "Authorization": `Bearer ${token}`,

            "Content-Type": "application/json"

        },

        body: JSON.stringify({

            title,

            description

        })

    });

    if (response.ok) {

        alert("Ticket Created");

        document.getElementById("title").value = "";

        document.getElementById("description").value = "";

        loadTickets();

    } else {

        alert("Unable to create ticket");

    }

}

// ---------------- LOAD TICKETS ----------------

async function loadTickets() {

    const response = await fetch(`${BASE_URL}/tickets`, {

        headers: {

            "Authorization": `Bearer ${token}`

        }

    });

    if (!response.ok) return;

    const tickets = await response.json();

    const table = document.getElementById("ticketTable");

    table.innerHTML = "";

    let open = 0;
    let progress = 0;
    let closed = 0;

    tickets.forEach(ticket => {

        table.innerHTML += `

        <tr>

            <td>${ticket.id}</td>

            <td>${ticket.title}</td>

            <td>${ticket.status}</td>

        </tr>

        `;

        if (ticket.status === "open")
            open++;

        else if (ticket.status === "in_progress")
            progress++;

        else if (ticket.status === "closed")
            closed++;

    });

    document.getElementById("total").innerText = tickets.length;

    document.getElementById("open").innerText = open;

    document.getElementById("progress").innerText = progress;

    document.getElementById("closed").innerText = closed;

}

// ---------------- AUTO LOAD ----------------

if (token) {

    loadTickets();

}