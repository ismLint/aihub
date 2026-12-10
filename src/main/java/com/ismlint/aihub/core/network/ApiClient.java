package com.ismlint.aihub.core.network;

import java.util.List;
import java.util.concurrent.TimeUnit;

import okhttp3.Interceptor;
import okhttp3.OkHttpClient;
import retrofit2.Retrofit;
import retrofit2.converter.gson.GsonConverterFactory;

/** Creates the shared REST client. Authentication interceptors can be supplied by the app container later. */
public final class ApiClient {
    private static final long CONNECT_TIMEOUT_SECONDS = 15;
    private static final long READ_TIMEOUT_SECONDS = 90;
    private static final long WRITE_TIMEOUT_SECONDS = 30;
    private static final long CALL_TIMEOUT_SECONDS = 120;

    private final Retrofit retrofit;

    public ApiClient(String baseUrl, List<Interceptor> interceptors) {
        OkHttpClient.Builder httpClient = new OkHttpClient.Builder()
                .connectTimeout(CONNECT_TIMEOUT_SECONDS, TimeUnit.SECONDS)
                .readTimeout(READ_TIMEOUT_SECONDS, TimeUnit.SECONDS)
                .writeTimeout(WRITE_TIMEOUT_SECONDS, TimeUnit.SECONDS)
                .callTimeout(CALL_TIMEOUT_SECONDS, TimeUnit.SECONDS);

        if (interceptors != null) {
            for (Interceptor interceptor : interceptors) {
                httpClient.addInterceptor(interceptor);
            }
        }

        this.retrofit = new Retrofit.Builder()
                .baseUrl(baseUrl)
                .client(httpClient.build())
                .addConverterFactory(GsonConverterFactory.create())
                .build();
    }

    public <T> T createService(Class<T> serviceType) {
        return retrofit.create(serviceType);
    }
}
