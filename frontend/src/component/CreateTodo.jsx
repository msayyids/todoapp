import React, { useContext, useEffect } from "react";
import { Form, Input, Switch, Select, DatePicker, Button } from "antd";
import { ApiContext } from "../context/context";
const { Option } = Select;

function TodoForm() {
    const { postData, loading, categories } = useContext(ApiContext);
    const [form] = Form.useForm();
    console.log(categories);
    const onFinish = async (values) => {
        const payload = {
            ...values,
            dueDate: values.dueDate.toISOString(),
        };
        console.log(payload);

        const res = await postData("http://localhost:8080/api/todos", payload);

        if (res?.status === 200 || res?.status === 201) {
            alert(res.data.message);
            form.resetFields();
            // reset category ke default pertama
            form.setFieldsValue({ categoryId: categories[0]?.categoryId || null });
        }
    };

    return (
        <div
            style={{
                display: "flex",
                justifyContent: "center",
                alignItems: "flex-start",
                width: "100%",
                paddingTop: 40,
            }}
        >
            <Form
                form={form}
                layout="inline"
                onFinish={onFinish}
                style={{
                    display: "flex",
                    flexWrap: "wrap",
                    gap: 15,
                    padding: 20,
                    border: "1px solid #ddd",
                    borderRadius: 8,
                    background: "#fafafa",
                }}
                initialValues={{
                    completed: false,
                    priority: "medium",
                }}
            >
                <Form.Item
                    label="Title"
                    name="title"
                    rules={[{ required: true, message: "Please enter title" }]}
                >
                    <Input placeholder="Todo title" style={{ width: 180 }} />
                </Form.Item>

                <Form.Item
                    label="Description"
                    name="description"
                    rules={[{ required: true, message: "Please enter description" }]}
                >
                    <Input placeholder="Todo description" style={{ width: 220 }} />
                </Form.Item>

                <Form.Item
                    label="Completed"
                    name="completed"
                    valuePropName="checked"
                >
                    <Switch checkedChildren="Done" unCheckedChildren="Not Yet" />
                </Form.Item>

                <Form.Item
                    label="Category"
                    name="categoryId"
                    rules={[{ required: true, message: "Select category" }]}
                >
                    <Select placeholder="Select Category" style={{ width: 160 }}>
                        {categories.map((item) => (
                            <Option key={item.Id} value={item.Id}>
                                {item.Name}
                            </Option>
                        ))}
                    </Select>
                </Form.Item>

                <Form.Item
                    label="Priority"
                    name="priority"
                    rules={[{ required: true, message: "Select priority" }]}
                >
                    <Select placeholder="Priority" style={{ width: 130 }}>
                        <Option value="high">High</Option>
                        <Option value="medium">Medium</Option>
                        <Option value="low">Low</Option>
                    </Select>
                </Form.Item>

                <Form.Item
                    label="Due Date"
                    name="dueDate"
                    rules={[{ required: true, message: "Select due date" }]}
                >
                    <DatePicker
                        showTime
                        format="YYYY-MM-DD HH:mm"
                        style={{ width: 200 }}
                    />
                </Form.Item>

                <Form.Item>
                    <Button type="primary" htmlType="submit" loading={loading}>
                        Create Todo
                    </Button>
                </Form.Item>
            </Form>
        </div>
    );
}

export default TodoForm;
