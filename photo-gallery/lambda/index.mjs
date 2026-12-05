import nodemailer from "nodemailer";

const transporter = nodemailer.createTransport({
    host: "smtp.gmail.com",
    port: 465,
    secure: true,
    auth: {
        user: process.env.MAIL_USER,
        pass: process.env.MAIL_PASS,
    },
});

export async function handler(event) {
    let data;
    try {
        data = JSON.parse(event.body);
        console.log("PHOTO_UPLOAD", data);
    } catch {
        return { statusCode: 400, body: "Body không phải dữ liệu JSON hợp lệ" };
    }

    const email = typeof data?.email === "string" ? data.email.trim() : "";
    if (!email.includes("@")) {
        return { statusCode: 400, body: "Email không hợp lệ" };
    }
    if (data.status !== "success" && data.status !== "failed") {
        return { statusCode: 400, body: "Status phải là success hoặc failed" };
    }

    try {
        await transporter.sendMail({
            from: process.env.MAIL_USER,
            to: email,
            subject: `Photo Gallery: upload ${data.status}`,
            text: [`Kết quả upload: ${data.status}`, `Tiêu đề: ${data.title || ""}`, `Mô tả: ${data.description || ""}`, `ID ảnh: ${data.photo_id || ""}`].join("\n"),
        });
        console.log("EMAIL_SENT", email);
        return { statusCode: 200, body: "Đã gửi email kết quả upload" };
    } catch (error) {
        console.error("SEND_MAIL_FAILED", error.message);
        return { statusCode: 502, body: "Không gửi được email" };
    }
}
