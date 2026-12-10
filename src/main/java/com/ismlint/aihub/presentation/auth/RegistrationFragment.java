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
import com.ismlint.aihub.databinding.FragmentRegistrationBinding;
import com.ismlint.aihub.presentation.auth.validation.AuthFormValidator;

public final class RegistrationFragment extends Fragment {
    private FragmentRegistrationBinding binding;
    private RegistrationViewModel viewModel;

    @Nullable
    @Override
    public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container,
                             @Nullable Bundle savedInstanceState) {
        binding = FragmentRegistrationBinding.inflate(inflater, container, false);
        return binding.getRoot();
    }

    @Override
    public void onViewCreated(@NonNull View view, @Nullable Bundle savedInstanceState) {
        viewModel = new ViewModelProvider(this).get(RegistrationViewModel.class);
        binding.registerButton.setOnClickListener(v -> submit());
        binding.authorizationLink.setOnClickListener(v -> Navigation.findNavController(v).popBackStack());
        binding.termsCheckbox.setOnCheckedChangeListener((buttonView, isChecked) -> {
            if (isChecked) {
                binding.termsError.setVisibility(View.GONE);
            }
        });
    }

    private void submit() {
        AuthFormValidator.RegistrationResult result = viewModel.validate(
                textOf(binding.emailInput), textOf(binding.usernameInput),
                textOf(binding.passwordInput), textOf(binding.repeatPasswordInput),
                binding.termsCheckbox.isChecked());

        setError(binding.emailLayout, result.emailError);
        setError(binding.usernameLayout, result.usernameError);
        setError(binding.passwordLayout, result.passwordError);
        setError(binding.repeatPasswordLayout, result.repeatedPasswordError);
        binding.termsError.setText(result.termsError);
        binding.termsError.setVisibility(result.termsError == null ? View.GONE : View.VISIBLE);

        if (result.isValid()) {
            Snackbar.make(binding.getRoot(), R.string.registration_demo_valid, Snackbar.LENGTH_SHORT).show();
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
