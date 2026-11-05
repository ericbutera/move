"use client";

import { createContext } from "react";

// Only session presence crosses the server/client boundary, never the token.
export const SessionContext = createContext(false);
