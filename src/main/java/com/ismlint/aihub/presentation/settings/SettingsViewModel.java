package com.ismlint.aihub.presentation.settings;

import androidx.annotation.NonNull;
import androidx.lifecycle.LiveData;
import androidx.lifecycle.MutableLiveData;
import androidx.lifecycle.ViewModel;
import com.ismlint.aihub.data.settings.SettingsRepository;

public final class SettingsViewModel extends ViewModel {
    private final SettingsRepository repository;
    private final MutableLiveData<String> theme;
    private final MutableLiveData<String> language;
    private final MutableLiveData<Boolean> sendOnEnter;
    private final MutableLiveData<Boolean> showHistory;
    private final MutableLiveData<Boolean> notifications;

    public SettingsViewModel(@NonNull SettingsRepository repository) {
        this.repository = repository;
        theme = new MutableLiveData<>(repository.getTheme());
        language = new MutableLiveData<>(repository.getLanguage());
        sendOnEnter = new MutableLiveData<>(repository.isSendOnEnter());
        showHistory = new MutableLiveData<>(repository.isShowHistory());
        notifications = new MutableLiveData<>(repository.isNotificationsEnabled());
    }
    public LiveData<String> getTheme() { return theme; }
    public LiveData<String> getLanguage() { return language; }
    public LiveData<Boolean> getSendOnEnter() { return sendOnEnter; }
    public LiveData<Boolean> getShowHistory() { return showHistory; }
    public LiveData<Boolean> getNotifications() { return notifications; }
    public void setTheme(@NonNull String value) { repository.setTheme(value); theme.setValue(value); }
    public void setLanguage(@NonNull String value) { repository.setLanguage(value); language.setValue(value); }
    public void setSendOnEnter(boolean value) { repository.setSendOnEnter(value); sendOnEnter.setValue(value); }
    public void setShowHistory(boolean value) { repository.setShowHistory(value); showHistory.setValue(value); }
    public void setNotifications(boolean value) { repository.setNotificationsEnabled(value); notifications.setValue(value); }
}
