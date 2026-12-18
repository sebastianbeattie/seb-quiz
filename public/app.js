import Mini from "./mini.js";

const {
    vnode, useState, useEffect,
    a, button, div, form, h1, h2, header, input, label, main, p, section, span, strong,
} = Mini;

const playerKey = "quiz-player-token";
const adminKey = "quiz-admin-token";
const adminRefreshWindowMs = 10 * 60 * 1000;
const adminRefreshCheckMs = 30 * 1000;

const displayYes = "Yay";
const displayNo = "Nay";

class APIError extends Error {
    constructor(status, body) {
        super(body.detail || body.error || `Request failed (${status}).`);
        this.status = status;
        this.code = body.error;
    }
}

async function api(path, { token, method = "GET", body, signal } = {}) {
    const headers = {};
    if (token) headers.Authorization = `Bearer ${token}`;
    if (body !== undefined) headers["Content-Type"] = "application/json";
    const response = await fetch(path, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
        cache: "no-store",
        signal: AbortSignal.any([
            AbortSignal.timeout(10000),
            ...(signal ? [signal] : []),
        ]),
    });
    if (!response.ok) {
        const error = response.headers.get("Content-Type")?.includes("application/json")
            ? await response.json()
            : { detail: await response.text() };
        throw new APIError(response.status, error);
    }
    return response.status === 204 ? null : response.json();
}

function tokenExpiry(token) {
    try {
        const payload = token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
        return JSON.parse(atob(payload)).exp * 1000;
    } catch {
        return 0;
    }
}

function usePolling(path, token) {
    const [snapshot, setSnapshot] = useState({ data: null, error: "", terminal: false });
    const [channel] = useState(() => ({ refresh: null }));

    useEffect(() => {
        // Keep the last snapshot when a token is swapped (e.g. refreshed) to avoid a loading flash.
        if (!token) {
            setSnapshot({ data: null, error: "", terminal: false });
            return;
        }
        let active = true;
        let inFlight = null;
        let controller = null;

        function poll() {
            if (!active) return Promise.resolve();
            if (inFlight) return inFlight;
            controller = new AbortController();
            inFlight = (async () => {
                try {
                    const data = await api(path, { token, signal: controller.signal });
                    if (active) setSnapshot({ data, error: "", terminal: false });
                } catch (error) {
                    if (!active) return;
                    const terminal = error instanceof APIError && (
                        error.status === 401 || error.code === "UnauthorisedError" ||
                        (path === "/api/game/state" && error.status === 404)
                    );
                    setSnapshot(old => ({ ...old, error: error.message, terminal }));
                    if (terminal) {
                        active = false;
                        clearInterval(timer);
                    }
                } finally {
                    inFlight = null;
                }
            })();
            return inFlight;
        }

        const timer = setInterval(poll, 1000);
        channel.refresh = poll;
        poll();
        return () => {
            active = false;
            clearInterval(timer);
            controller?.abort();
            channel.refresh = null;
        };
    }, [path, token]);

    return { ...snapshot, refresh: () => channel.refresh?.() };
}

function ErrorMessage({ message, retrying = false }) {
    return message ? p({ class: "error", role: "alert" },
        message, retrying ? " Retrying automatically..." : "") : null;
}

function Page({ children, actions }) {
    return main({ class: "page" },
        header({ class: "toolbar" },
            div({ class: "toolbar-actions" },
                a({ href: "#/" }, "Home"),
                actions),
            span({}, "Click To Add Sebtitle")),
        children);
}

function PieChart({ yes, no }) {
    const total = yes + no;
    const percent = total ? yes / total * 100 : 0;
    return section({ class: "chart" },
        div({
            class: "pie",
            role: "img",
            "aria-label": total ? `${displayYes}: ${yes}. ${displayNo}: ${no}.` : "No answers yet",
            style: {
                background: total
                    ? `conic-gradient(var(--yes) 0% ${percent}%, var(--no) ${percent}% 100%)`
                    : "var(--empty-chart)",
            },
        }),
        p({ class: "legend" },
            span({ class: "yes-label" }, `${displayYes}: ${yes} (${Math.round(percent)}%)`),
            span({ class: "no-label" }, `${displayNo}: ${no} (${total ? Math.round(100 - percent) : 0}%)`)),
        p({}, total ? `${total} answer${total === 1 ? "" : "s"}` : "No answers yet"));
}

function Results({ questions, personal = false }) {
    return div({ class: "results" }, questions.map(question =>
        section({ class: "result", key: question.question_index },
            h2({}, `${question.question_index + 1}. ${question.question}`),
            personal && p({}, "Your answer: ",
                strong({}, question.answer === null ? "Not answered" : question.answer ? displayYes : displayNo)),
            vnode(PieChart, { yes: question.yes, no: question.no }))));
}

function Landing() {
    return main({ class: "landing" },
        button({
            class: "player-choice", "aria-label": "I'm a player",
            onclick: () => Mini.navigate("/player"),
        },
        span({ class: "choice-title" }, "I'm a player"),
        span({ class: "choice-hint" }, "Every vote counts!")),
        button({
            class: "admin-choice", "aria-label": "I'm running the game",
            onclick: () => Mini.navigate("/admin"),
        },
        span({ class: "choice-title" }, "I'm running the game"),
        span({ class: "choice-hint" }, "Just for Seb")));
}

function Player() {
    const [token, setToken] = useState(() => sessionStorage.getItem(playerKey));
    const [joinAttempt, setJoinAttempt] = useState(0);
    const [joinError, setJoinError] = useState("");
    const [actionError, setActionError] = useState("");
    const [submitting, setSubmitting] = useState(false);
    const [submittedIndex, setSubmittedIndex] = useState(null);
    const poll = usePolling("/api/game/state", token);

    useEffect(() => {
        if (token) return;
        const controller = new AbortController();
        setJoinError("");
        api("/api/player/token", { signal: controller.signal })
            .then(result => {
                if (controller.signal.aborted) return;
                sessionStorage.setItem(playerKey, result.token);
                setToken(result.token);
            })
            .catch(error => {
                if (!controller.signal.aborted) setJoinError(error.message);
            });
        return () => controller.abort();
    }, [token, joinAttempt]);

    const questionIndex = poll.data?.question_index;
    useEffect(() => {
        setActionError("");
        setSubmittedIndex(null);
    }, [questionIndex]);

    async function answer(value) {
        if (submitting || poll.error || !poll.data || poll.data.state !== "started") return;
        const index = poll.data.question_index;
        setSubmitting(true);
        setActionError("");
        try {
            await api("/api/game/answer", {
                method: "POST", token, body: { question_index: index, answer: value },
            });
            setSubmittedIndex(index);
        } catch (error) {
            setActionError(error.message);
        } finally {
            await poll.refresh();
            setSubmitting(false);
        }
    }

    function rejoin() {
        sessionStorage.removeItem(playerKey);
        setSubmittedIndex(null);
        setActionError("");
        setToken(null);
    }

    if (poll.terminal) {
        return vnode(Page, {},
            h1({}, "Player session ended"),
            p({}, "The game was reset or your player token expired."),
            vnode(ErrorMessage, { message: poll.error }),
            button({ onclick: rejoin }, "Join again"));
    }
    if (!token || !poll.data) {
        return vnode(Page, {},
            h1({}, "Joining the game..."),
            vnode(ErrorMessage, { message: joinError || poll.error, retrying: !!poll.error }),
            joinError && button({ onclick: () => setJoinAttempt(n => n + 1) }, "Try again"));
    }
    const state = poll.data;
    let content;
    if (state.state === "waiting") {
        content = section({ class: "waiting" },
            h2({}, "You're about to play"),
            h1({}, state.quiz_name),
            h2({}, "Waiting for the game to start...")
        );
    } else if (state.state === "ended") {
        content = section({},
            h1({}, "Game ended"),
            p({}, state.quiz_name),
            vnode(Results, { questions: state.questions, personal: true }));
    } else {
        content = section({ class: "question-screen" },
            p({}, `Question ${state.question_index + 1} of ${state.question_count}`),
            h1({}, state.question.question),
            state.has_answered
                ? section({},
                    p({}, `Your answer: ${state.answer ? displayYes : displayNo}`),
                    vnode(PieChart, { yes: state.stats.yes, no: state.stats.no }),
                    p({}, state.is_last_question ? "Waiting for the host to finish the game..." : "Waiting for the next question..."))
                : submittedIndex === state.question_index
                    ? p({ role: "status" }, "Answer saved. Loading results...")
                    : state.question.type === "yesno"
                        ? div({ class: "answer-buttons" },
                            button({ class: "yes", disabled: submitting || !!poll.error, onclick: () => answer(true) }, displayYes),
                            button({ class: "no", disabled: submitting || !!poll.error, onclick: () => answer(false) }, displayNo))
                        : p({ role: "alert" }, `Unsupported question type: ${state.question.type}`));
    }
    return vnode(Page, {},
        vnode(ErrorMessage, { message: poll.error, retrying: true }),
        vnode(ErrorMessage, { message: actionError }),
        content);
}

function Login({ onLogin }) {
    const [code, setCode] = useState("");
    const [error, setError] = useState("");
    const [busy, setBusy] = useState(false);

    async function login(event) {
        event.preventDefault();
        if (busy) return;
        setBusy(true);
        setError("");
        try {
            const result = await api("/api/login", { method: "POST", body: { code } });
            sessionStorage.setItem(adminKey, result.token);
            onLogin(result.token);
        } catch (error) {
            setError(error.message);
        } finally {
            setBusy(false);
        }
    }

    return section({ class: "login" },
        h1({}, "Run the game"),
        form({ onsubmit: login },
            label({ for: "totp" }, "Authenticator code"),
            input({
                id: "totp", name: "code", inputmode: "numeric", autocomplete: "one-time-code",
                pattern: "[0-9]{6}", maxlength: 6, required: true, value: code,
                oninput: event => setCode(event.target.value),
            }),
            button({ type: "submit", disabled: busy }, busy ? "Signing in..." : "Sign in")),
        vnode(ErrorMessage, { message: error }));
}

function Admin() {
    const [token, setToken] = useState(() => sessionStorage.getItem(adminKey));
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState("");
    const poll = usePolling("/api/admin/state", token);

    useEffect(() => {
        if (!token) return;
        let active = true;
        let refreshing = false;

        async function refreshIfExpiring() {
            if (!active || refreshing) return;
            if (tokenExpiry(token) - Date.now() > adminRefreshWindowMs) return;
            refreshing = true;
            try {
                const result = await api("/api/admin/refresh", { method: "POST", token });
                if (!active) return;
                sessionStorage.setItem(adminKey, result.token);
                setToken(result.token);
            } catch {
                // Retried on the next check; an expired token surfaces via polling as a sign-in prompt.
            } finally {
                refreshing = false;
            }
        }

        const timer = setInterval(refreshIfExpiring, adminRefreshCheckMs);
        document.addEventListener("visibilitychange", refreshIfExpiring);
        refreshIfExpiring();
        return () => {
            active = false;
            clearInterval(timer);
            document.removeEventListener("visibilitychange", refreshIfExpiring);
        };
    }, [token]);

    async function control(action) {
        if (busy || poll.error) return;
        if (action === "reset" && !confirm("Reset the game? All players and answers will be cleared.")) return;
        setBusy(true);
        setError("");
        try {
            await api(`/api/admin/${action}`, { method: "POST", token });
        } catch (error) {
            setError(error.message);
        } finally {
            await poll.refresh();
            setBusy(false);
        }
    }

    function signOut() {
        sessionStorage.removeItem(adminKey);
        setError("");
        setToken(null);
    }

    const actions = button({ class: "sign-out", disabled: busy, onclick: signOut }, "Sign out");
    if (!token) return vnode(Page, {}, vnode(Login, { onLogin: setToken }));
    if (poll.terminal) {
        return vnode(Page, { actions },
            h1({}, "Please sign in again"),
            vnode(ErrorMessage, { message: poll.error }),
            button({ onclick: signOut }, "Sign in"));
    }
    if (!poll.data) {
        return vnode(Page, { actions }, h1({}, "Loading game..."),
            vnode(ErrorMessage, { message: poll.error, retrying: true }));
    }
    const state = poll.data;
    const current = state.questions[state.question_index];
    const waiting = state.state === "waiting";
    const ended = state.state === "ended";
    const isLast = state.question_index === state.questions.length - 1;
    return vnode(Page, { actions },
        h1({}, state.quiz_name),
        p({}, `Active players: ${state.active_players}`),
        vnode(ErrorMessage, { message: poll.error, retrying: true }),
        vnode(ErrorMessage, { message: error }),
        button({
            class: "game-control", disabled: busy || !!poll.error,
            onclick: () => control(waiting ? "start" : ended ? "reset" : "next"),
        }, waiting ? "Start Game" : ended ? "Reset Game" : isLast ? "Finish Game" : "Next Question"),
        ended
            ? section({}, h2({}, "Game ended"), vnode(Results, { questions: state.questions }))
            : !waiting && section({},
                p({}, `Question ${state.question_index + 1} of ${state.questions.length}`),
                h2({}, current.question),
                vnode(PieChart, { yes: current.yes, no: current.no }),
                isLast && p({}, "This is the last question. Finish Game will end the game.")));
}

function App() {
    return vnode(Mini.Router, {
        routes: { "/": Landing, "/player": Player, "/admin": Admin },
        fallback: Landing,
    });
}

Mini.render(App, document.getElementById("app"));
