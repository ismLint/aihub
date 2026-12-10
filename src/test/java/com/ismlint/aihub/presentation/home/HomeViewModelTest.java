package com.ismlint.aihub.presentation.home;

import com.ismlint.aihub.data.chat.ChatRepository;
import androidx.arch.core.executor.testing.InstantTaskExecutorRule;

import org.junit.Test;
import org.junit.Rule;

import static org.junit.Assert.assertEquals;

public final class HomeViewModelTest {
    @Rule public final InstantTaskExecutorRule instantTaskExecutorRule = new InstantTaskExecutorRule();
    @Test
    public void sendMessageAddsUserAndMockAiMessages() {
        HomeViewModel viewModel = new HomeViewModel((prompt, model) -> "mock for " + model);

        viewModel.sendMessage("Hello");

        assertEquals(2, viewModel.getMessages().getValue().size());
        assertEquals("Hello", viewModel.getMessages().getValue().get(0).getText());
        assertEquals("mock for OpenAI", viewModel.getMessages().getValue().get(1).getText());
    }

    @Test
    public void selectedModelIsUsedByMockRepository() {
        ChatRepository repository = (prompt, model) -> model;
        HomeViewModel viewModel = new HomeViewModel(repository);

        viewModel.selectModel("Claude");
        viewModel.sendMessage("Hi");

        assertEquals("Claude", viewModel.getSelectedModel().getValue());
        assertEquals("Claude", viewModel.getMessages().getValue().get(1).getText());
    }
}
