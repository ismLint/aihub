package com.ismlint.aihub.data.remote;

/** DTO matching the backend error envelope: { "error": { ... } }. */
public final class ErrorEnvelopeDto {
    public ErrorDto error;

    public static final class ErrorDto {
        public String code;
        public String message;
        public String requestId;
    }
}
