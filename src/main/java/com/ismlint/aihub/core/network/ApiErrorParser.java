package com.ismlint.aihub.core.network;

import com.google.gson.Gson;
import com.google.gson.JsonParseException;
import com.ismlint.aihub.data.remote.ErrorEnvelopeDto;

/** Converts the backend error DTO into an app-level error without exposing raw response bodies. */
public final class ApiErrorParser {
    private final Gson gson;

    public ApiErrorParser(Gson gson) {
        this.gson = gson;
    }

    public ApiError parse(String responseBody) {
        if (responseBody == null || responseBody.trim().isEmpty()) {
            return unknownError();
        }
        try {
            ErrorEnvelopeDto envelope = gson.fromJson(responseBody, ErrorEnvelopeDto.class);
            if (envelope == null || envelope.error == null) {
                return unknownError();
            }
            ErrorEnvelopeDto.ErrorDto error = envelope.error;
            return new ApiError(valueOrDefault(error.code, "unknown_error"),
                    valueOrDefault(error.message, "The request could not be completed."),
                    error.requestId);
        } catch (JsonParseException ignored) {
            return unknownError();
        }
    }

    private static ApiError unknownError() {
        return new ApiError("unknown_error", "The request could not be completed.", null);
    }

    private static String valueOrDefault(String value, String fallback) {
        return value == null || value.trim().isEmpty() ? fallback : value;
    }
}
