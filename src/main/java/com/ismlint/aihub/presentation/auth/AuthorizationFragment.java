package com.ismlint.aihub.presentation.auth;

import android.os.Bundle;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;

import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;

import com.google.android.material.snackbar.Snackbar;
import com.ismlint.aihub.R;
import com.ismlint.aihub.databinding.FragmentAuthorizationBinding;
import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.presentation.auth.validation.AuthFormValidator;

public final class AuthorizationFragment extends Fragment {
    private FragmentAuthorizationBinding binding;
    private AuthorizationViewModel viewModel;

    @Nullable
    @Override
    public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container,
                             @Nullable Bundle savedInstanceState) {
        binding = FragmentAuthorizationBinding.inflate(inflater, container, false);
        return binding.getRoot();
    }

    @Override
    public void onViewCreated(@NonNull View view, @Nullable Bundle savedInstanceState) {
        AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
        viewModel = new ViewModelProvider(this, new AuthorizationViewModelFactory(
                app.getAppContainer().demoUserRepository)).get(AuthorizationViewModel.class);
        binding.loginButton.setOnClickListener(v -> submit());
        binding.registrationLink.setOnClickListener(v ->
                Navigation.findNavController(v).navigate(R.id.action_authorization_to_registration));
    }

    private void submit() {
        AuthFormValidator.LoginResult result = viewModel.validate(
                textOf(binding.identityInput), textOf(binding.passwordInput));
        setError(binding.identityLayout, result.identityError);
        setError(binding.passwordLayout, result.passwordError);
        if (result.isValid()) {
            AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
            app.getAppContainer().sessionRepository.markLoggedIn(
                    app.getAppContainer().demoUserRepository.getUsername(),
                    app.getAppContainer().demoUserRepository.getEmail());
            Navigation.findNavController(binding.getRoot()).navigate(R.id.action_authorization_to_home);
        }
    }

    private static String textOf(android.widget.EditText editText) {
        return editText.getText() == null ? "" : editText.getText().toString();
    }

    private static void setError(com.google.android.material.textfield.TextInputLayout layout, String error) {
        layout.setErrorEnabled(error != null);
        layout.setError(error);
    }

    @Override
    public void onDestroyView() {
        super.onDestroyView();
        binding = null;
    }
}
