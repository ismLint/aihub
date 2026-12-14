package com.ismlint.aihub.presentation.home;

import android.animation.ValueAnimator;
import android.os.Bundle;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;
import android.widget.LinearLayout;
import android.widget.TextView;

import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;

import com.google.android.material.snackbar.Snackbar;
import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.R;
import com.ismlint.aihub.data.chat.ChatMessage;
import com.ismlint.aihub.databinding.FragmentHomeBinding;

import java.util.List;

public final class HomeFragment extends Fragment {
    private FragmentHomeBinding binding;
    private HomeViewModel viewModel;
    private ValueAnimator welcomeColorAnimator;
    private ValueAnimator welcomePulseAnimator;

    @Nullable @Override
    public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container,
                             @Nullable Bundle savedInstanceState) {
        binding = FragmentHomeBinding.inflate(inflater, container, false);
        return binding.getRoot();
    }

    @Override
    public void onViewCreated(@NonNull View view, @Nullable Bundle savedInstanceState) {
        HomeViewModelFactory factory = new HomeViewModelFactory(
                ((AIHubApplication) requireActivity().getApplication()).getAppContainer().chatRepository);
        viewModel = new ViewModelProvider(this, factory).get(HomeViewModel.class);

        binding.menuButton.setOnClickListener(v -> binding.homeDrawer.openDrawer(Gravity.START));
        binding.drawerNewChat.setOnClickListener(v -> { viewModel.startNewChat(); binding.homeDrawer.closeDrawer(Gravity.START); });
        binding.drawerHistory.setOnClickListener(v -> navigate(v, R.id.action_home_to_history));
        binding.drawerProfile.setOnClickListener(v -> navigate(v, R.id.action_home_to_profile));
        binding.drawerSettings.setOnClickListener(v -> navigate(v, R.id.action_home_to_settings));
        binding.drawerProviders.setOnClickListener(v -> navigate(v, R.id.action_home_to_providers));
        binding.drawerLogout.setOnClickListener(v -> logout());
        binding.modelSelector.setOnClickListener(v -> showModelPicker());
        binding.profileButton.setOnClickListener(v -> navigate(v, R.id.action_home_to_profile));
        binding.addImageButton.setOnClickListener(v -> Snackbar.make(binding.getRoot(),
                R.string.image_demo_message, Snackbar.LENGTH_SHORT).show());
        binding.sendButton.setOnClickListener(v -> send());
        binding.messageInput.setOnEditorActionListener((v, actionId, event) -> {
            send();
            return true;
        });

        viewModel.getSelectedModel().observe(getViewLifecycleOwner(), binding.modelName::setText);
        viewModel.getMessages().observe(getViewLifecycleOwner(), this::renderMessages);
        binding.welcomeMessage.setText(getString(R.string.home_welcome,
                ((AIHubApplication) requireActivity().getApplication()).getAppContainer()
                        .sessionRepository.getUsername()));
        startWelcomeAnimation();
    }

    private void startWelcomeAnimation() {
        welcomeColorAnimator = ValueAnimator.ofFloat(0f, 1f);
        welcomeColorAnimator.setDuration(5200);
        welcomeColorAnimator.setRepeatCount(ValueAnimator.INFINITE);
        welcomeColorAnimator.setRepeatMode(ValueAnimator.REVERSE);
        welcomeColorAnimator.addUpdateListener(animation -> {
            if (binding != null) {
                binding.welcomeGlow.setColorPhase((Float) animation.getAnimatedValue());
            }
        });
        welcomeColorAnimator.start();

        welcomePulseAnimator = ValueAnimator.ofFloat(0f, 1f);
        welcomePulseAnimator.setDuration(1800);
        welcomePulseAnimator.setStartDelay(200);
        welcomePulseAnimator.setRepeatCount(ValueAnimator.INFINITE);
        welcomePulseAnimator.setRepeatMode(ValueAnimator.REVERSE);
        welcomePulseAnimator.setInterpolator(new android.view.animation.AccelerateDecelerateInterpolator());
        welcomePulseAnimator.addUpdateListener(animation -> {
            if (binding == null) return;
            float progress = (Float) animation.getAnimatedValue();
            binding.welcomeGlow.setAlpha(0.13f + progress * 0.10f);
            float scale = 1.0f + progress * 0.035f;
            binding.welcomeGlow.setScaleX(scale);
            binding.welcomeGlow.setScaleY(scale);
        });
        welcomePulseAnimator.start();
    }

    private void navigate(@NonNull View view, int action) {
        binding.homeDrawer.closeDrawer(Gravity.START);
        Navigation.findNavController(view).navigate(action);
    }

    private void logout() {
        ((AIHubApplication) requireActivity().getApplication()).getAppContainer().sessionRepository.clearSession();
        Navigation.findNavController(binding.getRoot()).popBackStack(R.id.authorizationFragment, false);
    }

    private void showModelPicker() {
        androidx.appcompat.widget.PopupMenu menu = new androidx.appcompat.widget.PopupMenu(
                requireContext(), binding.modelSelector);
        String[] models = getResources().getStringArray(R.array.ai_models);
        for (String model : models) menu.getMenu().add(model).setOnMenuItemClickListener(item -> {
            viewModel.selectModel(item.getTitle().toString());
            return true;
        });
        menu.show();
    }

    private void send() {
        viewModel.sendMessage(binding.messageInput.getText().toString());
        binding.messageInput.setText("");
    }

    private void renderMessages(@NonNull List<ChatMessage> messages) {
        binding.messagesContainer.removeAllViews();
        if (messages.isEmpty()) {
            binding.messagesContainer.addView(binding.welcomeContainer);
            binding.messagesContainer.setGravity(Gravity.CENTER);
            return;
        }
        binding.messagesContainer.setGravity(Gravity.BOTTOM);
        for (ChatMessage message : messages) {
            LinearLayout bubble = new LinearLayout(requireContext());
            bubble.setOrientation(LinearLayout.VERTICAL);
            bubble.setGravity(Gravity.START);
            bubble.setPadding(16, 12, 16, 12);
            bubble.setBackgroundResource(message.isFromUser()
                    ? R.drawable.bg_message_user : R.drawable.bg_message_ai);
            MarkdownRenderer.render(requireContext(), bubble, message.getText());
            LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(
                    message.isFromUser() ? ViewGroup.LayoutParams.WRAP_CONTENT : 270,
                    ViewGroup.LayoutParams.WRAP_CONTENT);
            params.gravity = message.isFromUser() ? Gravity.END : Gravity.START;
            params.setMargins(0, 6, 0, 6);
            binding.messagesContainer.addView(bubble, params);
        }
        binding.messagesScroll.post(() -> binding.messagesScroll.fullScroll(View.FOCUS_DOWN));
    }

    @Override public void onDestroyView() {
        if (welcomeColorAnimator != null) welcomeColorAnimator.cancel();
        if (welcomePulseAnimator != null) welcomePulseAnimator.cancel();
        welcomeColorAnimator = null;
        welcomePulseAnimator = null;
        super.onDestroyView();
        binding = null;
    }
}
